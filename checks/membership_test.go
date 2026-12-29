package checks

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"cloud.google.com/go/spanner"

	mExists "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/exists_type"
	mIsTrue "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/in_is_true_none"
	mNull "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/in_null_none"
	mValue "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/in_value"
	mNotExists "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/not_exists_type"
	mNotIsTrue "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/not_in_is_true_none"
	mNotNull "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/not_in_null_none"
	mNotValue "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/not_in_value"
	rExists "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/exists_type"
	rIsTrue "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/in_is_true_none"
	rNull "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/in_null_none"
	rValue "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/in_value"
	rNotExists "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/not_exists_type"
	rNotIsTrue "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/not_in_is_true_none"
	rNotNull "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/not_in_null_none"
	rNotValue "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/not_in_value"
)

type boolReader func(context.Context) ([]bool, error)

// See DESIGN.md, Upstream constraints & workarounds. Compare the original
// statement, a nullable database/sql destination, and the generated []bool
// reader. A hint may stop generation before the scan problem can arise.
func testMembership(t *testing.T, ctx context.Context, client *spanner.Client, db *sql.Conn) {
	readers := map[string][2]boolReader{
		"in-null-none":        {rNull.New(db).Probe, mNull.New(db).Probe},
		"not-in-null-none":    {rNotNull.New(db).Probe, mNotNull.New(db).Probe},
		"in-is-true-none":     {rIsTrue.New(db).Probe, mIsTrue.New(db).Probe},
		"not-in-is-true-none": {rNotIsTrue.New(db).Probe, mNotIsTrue.New(db).Probe},
		"in-value":            {rValue.New(db).Probe, mValue.New(db).Probe},
		"not-in-value":        {rNotValue.New(db).Probe, mNotValue.New(db).Probe},
		"exists-type":         {rExists.New(db).Probe, mExists.New(db).Probe},
		"not-exists-type":     {rNotExists.New(db).Probe, mNotExists.New(db).Probe},
	}
	var input struct {
		Cases []struct{ ID, SQL, SQLC, Value string }
	}
	raw, err := os.ReadFile("../cases/membership.json")
	requireOK(t, err)
	requireOK(t, json.Unmarshal(raw, &input))
	checked := 0
	for _, tc := range input.Cases {
		if tc.Value == "" {
			continue
		}
		checked++
		pair, generated := readers[tc.ID]
		delete(readers, tc.ID)
		t.Run(tc.ID, func(t *testing.T) {
			if generated && tc.SQLC != "[]bool" || !generated && tc.SQLC != "at" {
				t.Fatalf("unexpected reader coverage for %q", tc.SQLC)
			}
			want := sql.NullBool{Valid: tc.Value != "NULL", Bool: tc.Value == "true"}
			tx := client.Single()
			defer tx.Close()
			rows := 0
			err := tx.Query(ctx, spanner.Statement{SQL: tc.SQL}).Do(func(r *spanner.Row) error {
				rows++
				if r.Size() != 1 || r.ColumnName(0) != "ok" || r.ColumnType(0).GetCode().String() != "BOOL" {
					return fmt.Errorf("expected one BOOL named ok, got %v", r)
				}
				var got spanner.NullBool
				if err := r.Columns(&got); err != nil {
					return err
				}
				if got.Valid != want.Valid || got.Valid && got.Bool != want.Bool {
					return fmt.Errorf("native result %v, want %s", got, tc.Value)
				}
				return nil
			})
			requireOK(t, err)
			if rows != 1 {
				t.Fatalf("expected one native row, got %d", rows)
			}
			var nullable sql.NullBool
			requireOK(t, db.QueryRowContext(ctx, tc.SQL).Scan(&nullable))
			if nullable != want {
				t.Fatalf("nullable scan %v, want %s", nullable, tc.Value)
			}
			outcome := "no reader (parse error)"
			if generated {
				old := checkBoolReader(t, ctx, "release", pair[0], want)
				tip := checkBoolReader(t, ctx, "main", pair[1], want)
				outcome = old + " / " + tip
			}
			observe("membership/"+tc.ID, "native=%s, sql.NullBool=%s, %s", tc.Value, tc.Value, outcome)
		})
	}
	if checked != 12 || len(readers) != 0 {
		t.Fatalf("expected 12 controls and all reader pairs, checked %d, unused %v", checked, readers)
	}
}

func checkBoolReader(t *testing.T, ctx context.Context, version string, read boolReader, want sql.NullBool) string {
	t.Helper()
	got, err := read(ctx)
	if !want.Valid {
		const diagnostic = `sql: Scan error on column index 0, name "ok": sql/driver: couldn't convert <nil> (<nil>) into type bool`
		if err == nil || err.Error() != diagnostic || len(got) != 0 {
			t.Fatalf("%s: expected NULL-to-bool scan error, got %v with %v", version, got, err)
		}
		return "NULL scan error"
	}
	if err != nil || len(got) != 1 || got[0] != want.Bool {
		t.Fatalf("%s: expected one %t, got %v with %v", version, want.Bool, got, err)
	}
	return fmt.Sprint(got[0])
}
