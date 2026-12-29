package memefish_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/cloudspannerecosystem/memefish"
	"github.com/cloudspannerecosystem/memefish/ast"
)

// See DESIGN.md, Upstream constraints & workarounds. A parse failure,
// a failed reparse, and a stable rendering that loses information require
// different checks. In particular, a recovered AST can still print valid SQL.
func TestParserCases(t *testing.T) {
	version := moduleVersion(t)
	raw, err := os.ReadFile("../../cases/parser.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Cases []struct {
			ID, SQL, Memefish, Error, Rendered string
			ReleaseError                       string `json:"release_error"`
		}
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Cases) != 100 {
		t.Fatalf("got %d parser cases, want 100", len(data.Cases))
	}
	for _, c := range data.Cases {
		t.Run(c.ID, func(t *testing.T) {
			if version == "v0.9.0" && c.ReleaseError != "" {
				checkSyntaxError(t, c.SQL, c.ReleaseError)
				return
			}
			switch c.Memefish {
			case "ok":
				roundTrip(t, c.SQL)
			case "reject":
				checkSyntaxError(t, c.SQL, c.Error)
			case "reparse", "type", "span", "filter":
				stmt := parse(t, c.SQL)
				if got := stmt.SQL(); got != c.Rendered {
					t.Fatalf("SQL() = %q, want %q", got, c.Rendered)
				}
				switch c.Memefish {
				case "reparse":
					checkSyntaxError(t, c.Rendered, c.Error)
				case "type":
					table, ok := stmt.(*ast.CreateTable)
					if !ok || len(table.Columns) != 3 {
						t.Fatalf("expected three columns, got %T", stmt)
					}
					// #512. The quoted PROTO name and the bare built-in
					// both become DATE before SQL() even runs.
					for _, col := range table.Columns[1:] {
						typ, ok := col.Type.(*ast.ScalarSchemaType)
						if !ok || typ.Name != ast.DateTypeName {
							t.Errorf("%s became %T (%s)", col.Name.Name, col.Type, col.Type.SQL())
						}
					}
				case "span":
					// #503. End points at the comma, excluding that byte.
					if int(stmt.End()) != len(c.SQL)-1 || c.SQL[stmt.End()] != ',' {
						t.Errorf("unexpected span end %d for %q", stmt.End(), c.SQL)
					}
				case "filter":
					// #540. Omitted WHERE is represented as offset zero.
					for n := range ast.Preorder(stmt) {
						if f, ok := n.(*ast.GQLFilter); ok && f.Where == 0 {
							return
						}
					}
					t.Fatal("missing GQL FILTER with zero WHERE position")
				}
			default:
				t.Fatalf("unknown memefish outcome %q", c.Memefish)
			}
		})
	}
}

func checkSyntaxError(t *testing.T, sql, want string) {
	t.Helper()
	stmt, err := memefish.ParseStatement("", sql)
	if err == nil || err.Error() != want {
		t.Fatalf("got %T with %v, want %q for %s", stmt, err, want, sql)
	}
}
