// This separate module keeps the parser out of the generated reader builds.
package zetajones_test

import (
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/sqlc-dev/zetajones/ast"
	"github.com/sqlc-dev/zetajones/parser"
)

func parserModule(t *testing.T, info *debug.BuildInfo) string {
	t.Helper()
	for _, dep := range info.Deps {
		if dep.Path == "github.com/sqlc-dev/zetajones" && dep.Replace == nil && dep.Sum != "" {
			return dep.Version + " " + dep.Sum
		}
	}
	t.Fatal("missing or replaced zetajones dependency")
	return ""
}

func readJSON(t *testing.T, path string, out any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatal(err)
	}
}

func TestParserBoundary(t *testing.T) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("missing build info")
	}
	want := parserModule(t, info)
	builds := []string{"release", "main"}
	for _, build := range builds {
		b, err := buildinfo.ReadFile("../../.tmp/bin/sqlc-" + build)
		if err != nil {
			t.Fatal(err)
		}
		if got := parserModule(t, b); got != want {
			t.Fatalf("%s links zetajones %s, probe uses %s", build, got, want)
		}
	}

	type input struct{ ID, SQL, Zetajones string }
	var inputs, membership struct{ Cases []input }
	readJSON(t, "../../cases/sqlc/cases.json", &inputs)
	readJSON(t, "../../cases/membership.json", &membership)
	var report struct {
		Cases map[string]map[string]struct {
			Parse struct{ Status, Error string }
		}
	}
	readJSON(t, "../../.tmp/sqlc.json", &report)

	// DESIGN.md, Upstream constraints & workarounds. sqlc parse also converts
	// the tree. An empty list can be a successful parse of a skipped statement.
	var failed, skipped, kept int
	expected := make(map[string]string)
	for _, c := range membership.Cases {
		expected[c.ID] = c.Zetajones
		if c.ID != "in-hint" {
			inputs.Cases = append(inputs.Cases, c)
		}
	}
	if len(inputs.Cases) != 103 || len(report.Cases) != len(inputs.Cases) {
		t.Fatal("expected 103 inputs and matching sqlc observations")
	}
	for _, c := range inputs.Cases {
		nodes, err := parser.Parse(t.Context(), strings.NewReader(c.SQL))
		status, diagnostic := "ok", ""
		switch {
		case err != nil:
			// A trailing token can leave a partial statement alongside an error.
			failed++
			status, diagnostic = "error", "Error: parse error: "+err.Error()
		case len(nodes) != 1:
			t.Fatalf("%s: got %d statements, want one", c.ID, len(nodes))
		case c.ID == "index":
			if _, ok := nodes[0].(*ast.CreateIndexStatement); !ok {
				t.Fatalf("expected CREATE INDEX, got %T", nodes[0])
			}
			skipped++
			status = "empty"
		case c.ID == "pipe":
			q, ok := nodes[0].(*ast.QueryStatement)
			if !ok || q.Query == nil || len(q.Query.PipeOperators) != 1 {
				t.Fatal("expected one pipe operator")
			}
			skipped++
			status = "empty"
		default:
			kept++
		}
		t.Run(c.ID, func(t *testing.T) {
			checkGraphOption(t, c.ID, c.SQL, nodes, err)
			if want, ok := expected[c.ID]; ok {
				checkMembership(t, c.SQL, want, nodes, err)
			}
			for _, build := range builds {
				got := report.Cases[c.ID][build].Parse
				if got.Status != status || got.Error != diagnostic {
					t.Errorf("%s parse = %+v, want %s %s", build, got, status, diagnostic)
				}
			}
		})
	}
	t.Logf("zetajones %s: %d syntax errors, %d statements skipped by sqlc, %d retained", want, failed, skipped, kept)
	if failed != 55 || skipped != 2 || kept != 46 {
		t.Fatal("unexpected parser comparison, review the fixture outcomes")
	}
}

// sqlc retains the original query text even when its converted AST omits
// details. Inspect the hint owner directly in the upstream syntax tree.
func checkMembership(t *testing.T, sql, expected string, nodes []ast.Statement, err error) {
	t.Helper()
	if expected == "at" {
		want := fmt.Sprintf(`Syntax error: Unexpected "@" [at 1:%d]`, strings.Index(sql, "@")+1)
		if err == nil || err.Error() != want {
			t.Errorf("got %v, want %s", err, want)
		}
		return
	}
	if expected != "ok" || err != nil || len(nodes) != 1 {
		t.Fatalf("expected one query, got %d nodes with %v", len(nodes), err)
	}
	var visit func(ast.Node)
	count := 0
	visit = func(n ast.Node) {
		switch x := n.(type) {
		case *ast.InExpression:
			count++
			if x.IsNot != strings.Contains(sql, " NOT IN ") {
				t.Errorf("incorrect IN negation in %s", sql)
			}
		case *ast.ExpressionSubquery:
			if x.Modifier == "EXISTS" {
				count++
				if (x.Hint != nil) != strings.Contains(sql, "@{") ||
					(x.Hint != nil && (len(x.Hint.Entries) != 1 || x.Hint.Pos() != strings.Index(sql, "@{"))) {
					t.Errorf("expected the hint on the EXISTS subquery in %s", sql)
				}
			}
		}
		for _, child := range n.Children() {
			visit(child)
		}
	}
	visit(nodes[0])
	if count != 1 {
		t.Errorf("got %d membership predicates in %s", count, sql)
	}
}

// Changing the language feature set alone does not reserve GRAPH_TABLE.
// Compare this opt-in parser mode separately from the two stock sqlc builds.
func checkGraphOption(t *testing.T, id, sql string, original []ast.Statement, parseErr error) {
	t.Helper()
	nodes, err := parser.ParseMultipleWithOptions(sql, parser.Options{ReserveGraphTable: true})
	if id != "graph-table" {
		if fmt.Sprint(err) != fmt.Sprint(parseErr) || !reflect.DeepEqual(nodes, original) {
			t.Errorf("reserving GRAPH_TABLE changed another fixture (%s)", id)
		}
		return
	}
	if parseErr == nil || err != nil || len(nodes) != 1 {
		t.Fatalf("expected only the reserved form to parse, got default %v, reserved %v (%d statements)", parseErr, err, len(nodes))
	}
	stmt, ok := nodes[0].(*ast.QueryStatement)
	if !ok || stmt.Query == nil {
		t.Fatalf("expected graph query, got %T", nodes[0])
	}
	sel, ok := stmt.Query.QueryExpr.(*ast.Select)
	if !ok || sel.From == nil {
		t.Fatal("expected SELECT with FROM")
	}
	if _, ok := sel.From.TableExpression.(*ast.GraphTableQuery); !ok {
		t.Fatalf("expected GraphTableQuery, got %T", sel.From.TableExpression)
	}
}

func TestGraphTableAsName(t *testing.T) {
	const sql = "SELECT * FROM GRAPH_TABLE"
	if _, err := parser.ParseStatement(sql); err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseStatementWithOptions(sql, parser.Options{ReserveGraphTable: true}); err == nil {
		t.Fatal("expected the reserved word to be unavailable as an unquoted table name")
	}
}
