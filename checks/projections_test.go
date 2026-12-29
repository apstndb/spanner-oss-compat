package checks

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"cloud.google.com/go/spanner"
	"github.com/apstndb/spanner-oss-compat/gen/yo/items"
)

type testcase struct {
	Case, Table, Index  string
	Columns, Duplicates []string
}

func fixtures(t *testing.T) []testcase {
	t.Helper()
	raw, err := os.ReadFile("../cases/yo/readers.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []testcase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 10 || len(readers) != len(cases) {
		t.Fatal("expected ten readers")
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		a := readers[tc.Case]
		if seen[tc.Case] || a.Read == nil || a.Find == nil || (len(tc.Duplicates) > 0) != (a.Reduced != nil) {
			t.Fatalf("invalid reader for %s", tc.Case)
		}
		seen[tc.Case] = true
	}
	return cases
}

func distinct(columns []string) []string {
	var out []string
	for _, c := range columns {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

type recorder struct{ items.YORODB }
type readRequest struct {
	table, index string
	columns      []string
}

// Stop at the call boundary before the generated reader dereferences an iterator.
func (recorder) ReadUsingIndex(_ context.Context, table, index string, _ spanner.KeySet, columns []string) *spanner.RowIterator {
	panic(readRequest{table, index, columns})
}

func checkProjection(t *testing.T, tc testcase, call runCall, columns []string) {
	t.Helper()
	defer func() {
		value := recover()
		got, ok := value.(readRequest)
		if !ok || got.table != tc.Table || got.index != tc.Index || !slices.Equal(got.columns, columns) {
			t.Fatalf("ReadUsingIndex got %#v, want %s %s %v", value, tc.Table, tc.Index, columns)
		}
	}()
	_, _ = call(t.Context(), recorder{}, spanner.AllKeys())
}

func TestProjections(t *testing.T) {
	for _, tc := range fixtures(t) {
		t.Run(tc.Case, func(t *testing.T) {
			a := readers[tc.Case]
			checkProjection(t, tc, a.Read, tc.Columns)
			if a.Reduced != nil {
				checkProjection(t, tc, a.Reduced, distinct(tc.Columns))
			}
		})
	}
}
