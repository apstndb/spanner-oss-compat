package checks

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"cloud.google.com/go/spanner"
	_ "github.com/googleapis/go-sql-spanner"
	"google.golang.org/grpc/codes"

	mAlias "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/alias"
	mID "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/by_id"
	mCatalog "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/catalog_star"
	mExplicit "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/reserved_explicit"
	mStar "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/reserved_star"
	mArray "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/struct_array"
	mUnnest "github.com/apstndb/spanner-oss-compat/gen/sqlc/main/unnest_star"
	rAlias "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/alias"
	rID "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/by_id"
	rCatalog "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/catalog_star"
	rExplicit "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/reserved_explicit"
	rStar "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/reserved_star"
	rArray "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/struct_array"
	rUnnest "github.com/apstndb/spanner-oss-compat/gen/sqlc/release/unnest_star"
)

type sqlCase struct {
	ID, Kind, SQL string
	Types         []string
}

const stored = "not-the-column-name"

func testSQLC(t *testing.T, ctx context.Context, name string, omni bool) {
	var input struct {
		Schemas map[string]string
		Cases   []sqlCase
	}
	raw, err := os.ReadFile("../cases/sqlc/cases.json")
	requireOK(t, err)
	requireOK(t, json.Unmarshal(raw, &input))
	pool, err := sql.Open("spanner", name)
	requireOK(t, err)
	defer pool.Close()
	// The driver's DDL batch is scoped to one connection. Submit the same
	// ordered setup on each runtime without waiting once per statement.
	db, err := pool.Conn(ctx)
	requireOK(t, err)
	defer db.Close()
	exec := func(statements ...string) {
		t.Helper()
		for _, s := range statements {
			if strings.TrimSpace(s) == "" {
				continue
			}
			if _, err := db.ExecContext(ctx, strings.TrimSpace(s)); err != nil {
				t.Fatalf("%s: %v", s, err)
			}
		}
	}
	exec("ALTER DATABASE sqlctest SET OPTIONS (default_sequence_kind='bit_reversed_positive')",
		"START BATCH DDL", input.Schemas["reserved"], input.Schemas["t"],
		"CREATE TABLE Owners(Id INT64 NOT NULL) PRIMARY KEY(Id)",
		"CREATE TABLE Events(Id INT64 NOT NULL, Seq INT64 NOT NULL) PRIMARY KEY(Id, Seq), INTERLEAVE IN Owners",
		"CREATE TABLE P(Id INT64 NOT NULL) PRIMARY KEY(Id)",
		"CREATE TABLE C(Id INT64 NOT NULL, Seq INT64 NOT NULL) PRIMARY KEY(Id, Seq), INTERLEAVE IN PARENT P",
		"CREATE SCHEMA app",
		"CREATE TABLE app.P(Id INT64 NOT NULL) PRIMARY KEY(Id)",
		"CREATE TABLE app.C(Id INT64 NOT NULL, Seq INT64 NOT NULL) PRIMARY KEY(Id, Seq), INTERLEAVE IN PARENT app.P")
	exec(strings.Split(input.Schemas["graph"], ";")...)
	var applied []string
	queries := 0
	for _, tc := range input.Cases {
		if tc.Kind == "ddl" {
			// Stamp exists only for the two ALTER controls. Keep SELECT * tests
			// on the exact original four-column T schema.
			if tc.ID == "alter-stamp" {
				exec("ALTER TABLE T ADD COLUMN Stamp TIMESTAMP DEFAULT (PENDING_COMMIT_TIMESTAMP()) OPTIONS(allow_commit_timestamp=true)")
			}
			exec(tc.SQL)
			if tc.ID == "drop-stamp-update" {
				exec("ALTER TABLE T DROP COLUMN Stamp")
			}
			applied = append(applied, tc.ID)
		}
	}
	if _, err := db.ExecContext(ctx, "RUN BATCH"); err != nil {
		t.Fatalf("ordered DDL batch including %v: %v", applied, err)
	}
	for _, id := range applied {
		observe("ddl/"+id, "applied")
	}
	exec("INSERT INTO QuoteTest (K, `ALL`) VALUES (1, 'not-the-column-name')",
		"INSERT INTO T (Id,S) VALUES (1,'sample')", "INSERT INTO Person (id) VALUES (1)",
		"INSERT INTO MyFirstTable (Name) VALUES ('sample')",
		"INSERT INTO MyFirstTable (Name) VALUES (NULL)",
		"CREATE CHANGE STREAM TrackT FOR ALL")
	var id, nullID int64
	requireOK(t, db.QueryRowContext(ctx, "SELECT Id FROM MyFirstTable WHERE Name='sample'").Scan(&id))
	requireOK(t, db.QueryRowContext(ctx, "SELECT Id FROM MyFirstTable WHERE Name IS NULL").Scan(&nullID))
	if id == nullID {
		t.Fatal("identity collision")
	}
	var minCounter int64
	requireOK(t, db.QueryRowContext(ctx, "SELECT MIN(BIT_REVERSE(Id, TRUE)) FROM MyFirstTable").Scan(&minCounter))
	if minCounter < 11000 {
		t.Fatalf("counter unexpectedly started below the DDL bound: %d", minCounter)
	}
	c := client(t, ctx, name)
	for _, tc := range input.Cases {
		if tc.Kind != "query" {
			continue
		}
		queries++
		t.Run("native/"+tc.ID, func(t *testing.T) { nativeQuery(t, ctx, c, tc, id, omni) })
	}
	if len(input.Cases) != 22 || queries != 15 {
		t.Fatal("expected seven DDL and fifteen query cases")
	}
	t.Run("generated", func(t *testing.T) {
		generated(t, ctx, db, id, nullID)
	})
	t.Run("membership", func(t *testing.T) {
		testMembership(t, ctx, c, db)
	})
}

func nativeQuery(t *testing.T, ctx context.Context, c *spanner.Client, tc sqlCase, id int64, omni bool) {
	stmt := spanner.Statement{SQL: tc.SQL}
	if tc.ID == "by-id" {
		stmt.Params = map[string]any{"id": id}
	}
	tx := c.Single()
	defer tx.Close()
	var records []*spanner.Row
	err := tx.Query(ctx, stmt).Do(func(r *spanner.Row) error {
		records = append(records, r)
		return nil
	})
	if tc.ID == "pipe" && !omni {
		if spanner.ErrCode(err) != codes.InvalidArgument || !strings.Contains(err.Error(), "Pipe query syntax not supported") || len(records) != 0 {
			t.Fatalf("expected emulator pipe rejection, got %v", err)
		}
		observe("native/"+tc.ID, "%s (pipe syntax)", spanner.ErrCode(err))
		return
	}
	requireOK(t, err)
	want := map[string]int{"in-hint": 4, "unnest-explicit": 2, "unnest-star": 2}[tc.ID]
	if want == 0 {
		want = 1
	}
	if len(records) != want {
		t.Fatalf("got %d rows want %d", len(records), want)
	}
	r := records[0]
	if r.Size() != len(tc.Types) {
		t.Fatalf("got %d columns want %v", r.Size(), tc.Types)
	}
	for i, typ := range tc.Types {
		if typ != "ARRAY<STRUCT<INT64>>" && r.ColumnType(i).GetCode().String() != typ {
			t.Fatalf("column %d: %v want %s", i, r.ColumnType(i), typ)
		}
	}
	switch tc.ID {
	case "in-hint":
		hits := 0
		for _, v := range records {
			var b bool
			requireOK(t, v.Columns(&b))
			if b {
				hits++
			}
		}
		if hits != 3 {
			t.Fatalf("got %d matches, want 3", hits)
		}
	case "star-except", "star-replace":
		var k int64
		var v string
		requireOK(t, r.Column(0, &k))
		requireOK(t, r.Column(1, &v))
		expected := "sample"
		if tc.ID == "star-replace" {
			expected += "x"
			var bytes []byte
			var doc spanner.NullJSON
			requireOK(t, r.Column(2, &bytes))
			requireOK(t, r.Column(3, &doc))
			if bytes != nil || doc.Valid {
				t.Fatal("expected NULL bytes and JSON")
			}
		}
		if k != 1 || v != expected {
			t.Fatalf("unexpected star result %d %q", k, v)
		}
	case "struct-array":
		var nested []*struct {
			X int64 `spanner:"x"`
		}
		requireOK(t, r.Columns(&nested))
		if len(nested) != 1 || nested[0] == nil || nested[0].X != 1 {
			t.Fatal("expected one struct with x = 1")
		}
	case "unnest-star", "unnest-explicit":
		var pairs []string
		for _, v := range records {
			var x int64
			var y string
			requireOK(t, v.Columns(&x, &y))
			pairs = append(pairs, fmt.Sprintf("%d/%s", x, y))
		}
		slices.Sort(pairs)
		if !slices.Equal(pairs, []string{"1/a", "2/b"}) {
			t.Fatalf("wrong UNNEST result %v", pairs)
		}
	case "reserved-star", "reserved-explicit":
		var k int64
		var v string
		requireOK(t, r.Columns(&k, &v))
		if k != 1 || v != stored {
			t.Fatalf("wrong reserved-column value %q", v)
		}
	case "catalog-star":
		var stream string
		var all bool
		requireOK(t, r.Column(2, &stream))
		requireOK(t, r.Column(3, &all))
		if stream != "TrackT" || !all {
			t.Fatal("wrong change stream")
		}
	case "by-id":
		var k int64
		var v string
		requireOK(t, r.Columns(&k, &v))
		if k != id || v != "sample" {
			t.Fatal("wrong native identity row")
		}
	case "alias", "one", "function-hint", "graph-table", "pipe":
		var x int64
		requireOK(t, r.Columns(&x))
		if x != 1 {
			t.Fatalf("got %d want 1", x)
		}
	default:
		t.Fatalf("no value check for %s", tc.ID)
	}
	observe("native/"+tc.ID, "rows=%d, columns=%d", len(records), r.Size())
}

// See DESIGN.md, Upstream constraints & workarounds, sqlc.
// Known defects are version-specific observations. A silent change in either
// direction must fail, including a fix that deserves a new baseline.
func generated(t *testing.T, ctx context.Context, db *sql.Conn, id, nullID int64) {
	t.Run("alias", func(t *testing.T) {
		for _, run := range []func(context.Context) (int64, error){rAlias.New(db).Probe, mAlias.New(db).Probe} {
			got, err := run(ctx)
			requireOK(t, err)
			if got != 1 {
				t.Fatalf("got %d", got)
			}
		}
		observe("generated/alias", "1 / 1")
	})
	t.Run("by-id", func(t *testing.T) {
		for key, value := range map[int64]sql.NullString{id: {String: "sample", Valid: true}, nullID: {}} {
			param := sql.NullInt64{Int64: key, Valid: true}
			old, err := rID.New(db).Probe(ctx, param)
			requireOK(t, err)
			tip, err := mID.New(db).Probe(ctx, param)
			requireOK(t, err)
			if old.Id != param || tip.Id != param || old.Name != value || tip.Name != value {
				t.Fatalf("wrong identity reads %v %v", old, tip)
			}
		}
		observe("generated/by-id", "string and NULL / string and NULL")
	})
	t.Run("reserved-star", func(t *testing.T) {
		old, err := rStar.New(db).Probe(ctx)
		requireOK(t, err)
		tip, err := mStar.New(db).Probe(ctx)
		requireOK(t, err)
		if len(old) != 1 || len(tip) != 1 || old[0].K != 1 || tip[0].K != 1 ||
			old[0].ALL != (sql.NullString{String: "ALL", Valid: true}) || tip[0].ALL != (sql.NullString{String: stored, Valid: true}) {
			t.Fatalf("expected the literal on release and stored value on main: %v %v", old, tip)
		}
		observe("generated/reserved-star", "literal ALL / stored value")
	})
	t.Run("reserved-explicit", func(t *testing.T) {
		old, err := rExplicit.New(db).Probe(ctx)
		requireOK(t, err)
		tip, err := mExplicit.New(db).Probe(ctx)
		requireOK(t, err)
		want := sql.NullString{String: stored, Valid: true}
		if len(old) != 1 || len(tip) != 1 || old[0].K != 1 || tip[0].K != 1 || old[0].ALL != want || tip[0].ALL != want {
			t.Fatalf("explicit reads %v %v", old, tip)
		}
		observe("generated/reserved-explicit", "stored value / stored value")
	})
	t.Run("catalog-star", func(t *testing.T) {
		old, err := rCatalog.New(db).Probe(ctx)
		if err == nil || !strings.Contains(err.Error(), `couldn't convert "ALL" into type bool`) || len(old) != 0 {
			t.Fatalf("expected ALL conversion failure, got %v %v", old, err)
		}
		tip, err := mCatalog.New(db).Probe(ctx)
		requireOK(t, err)
		if len(tip) != 1 || !tip[0].ALL || tip[0].CHANGESTREAMNAME != "TrackT" {
			t.Fatalf("wrong stream %v", tip)
		}
		observe("generated/catalog-star", "bool conversion error / true")
	})
	t.Run("unnest-star", func(t *testing.T) {
		old, err := rUnnest.New(db).Probe(ctx)
		requireOK(t, err)
		if len(old) != 2 || old[0] != "unnest" || old[1] != "unnest" {
			t.Fatalf("unexpected release result %v", old)
		}
		tip, err := mUnnest.New(db).Probe(ctx)
		if err == nil || !strings.Contains(err.Error(), "Unrecognized name: `unnest`") || len(tip) != 0 {
			t.Fatalf("expected unknown identifier, got %v %v", tip, err)
		}
		observe("generated/unnest-star", "two unnest literals / unknown identifier")
	})
	t.Run("struct-array", func(t *testing.T) {
		// Both readers use database/sql. The native control above decodes a
		// struct array. L0 separately checks the generator's inferred type.
		for _, run := range []func(context.Context) ([][]spanner.NullInt64, error){rArray.New(db).Probe, mArray.New(db).Probe} {
			got, err := run(ctx)
			if err == nil || !strings.Contains(err.Error(), "unsupported array element type ARRAY<STRUCT>") || len(got) != 0 {
				t.Fatalf("unexpected driver result %v %v", got, err)
			}
		}
		observe("generated/struct-array", "driver error / driver error")
	})
}
