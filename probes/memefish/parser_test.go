// Keep both memefish builds independent of the generator and runtime clients.
package memefish_test

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/cloudspannerecosystem/memefish"
	"github.com/cloudspannerecosystem/memefish/ast"
	"github.com/cloudspannerecosystem/memefish/token"
	"github.com/google/go-cmp/cmp"
)

type fixture struct {
	ID, SQL, Memefish string
}

func load(t *testing.T, name string) []fixture {
	t.Helper()
	raw, err := os.ReadFile("../../cases/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var data struct{ Cases []fixture }
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return data.Cases
}

func moduleVersion(t *testing.T) string {
	t.Helper()
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("missing build info")
	}
	var version string
	for _, dep := range info.Deps {
		if dep.Path == "github.com/cloudspannerecosystem/memefish" && dep.Replace == nil && dep.Sum != "" {
			version = dep.Version
		}
	}
	if version == "" || (os.Getenv("MEMEFISH_VERSION") != "" && version != os.Getenv("MEMEFISH_VERSION")) {
		t.Fatalf("missing, replaced or unexpected memefish module %q", version)
	}
	return version
}

func TestStatements(t *testing.T) {
	t.Log("memefish", moduleVersion(t))
	base := load(t, "sqlc/cases.json")
	members := load(t, "membership.json")
	if len(base) != 22 || len(members) != 82 {
		t.Fatal("review changes to the original or membership suite")
	}
	// in-hint belongs to both suites. Resolve its SQL once from the original.
	byID := make(map[string]string)
	for _, c := range base {
		if c.ID == "" || c.SQL == "" || byID[c.ID] != "" {
			t.Fatalf("empty or duplicate original case %q", c.ID)
		}
		byID[c.ID] = c.SQL
		if c.ID != "in-hint" {
			t.Run(c.ID, func(t *testing.T) { roundTrip(t, c.SQL) })
		}
	}
	for _, c := range members {
		if c.ID == "in-hint" && c.SQL == "" {
			c.SQL = byID[c.ID]
		} else if byID[c.ID] != "" {
			t.Fatalf("duplicate case %q", c.ID)
		}
		if c.ID == "" || c.SQL == "" {
			t.Fatalf("empty case %q", c.ID)
		}
		byID[c.ID] = c.SQL
		t.Run(c.ID, func(t *testing.T) {
			if c.Memefish != "ok" {
				checkRejection(t, c)
				return
			}
			stmt := roundTrip(t, c.SQL)
			checkPredicate(t, c.SQL, stmt)
		})
	}
	if len(byID) != 103 {
		t.Fatal("expected only in-hint to overlap")
	}
}

// DESIGN.md, Upstream constraints & workarounds. A recovered tree with
// BadExpr can render the rejected text. It is not a successful parse.
func checkRejection(t *testing.T, c fixture) {
	var want string
	switch c.Memefish {
	case "at", "param":
		tokenName := "@"
		if c.Memefish == "param" {
			tokenName = "<param>"
		}
		want = fmt.Sprintf("syntax error: :1:%d: expected token (, UNNEST, but: %s", strings.Index(c.SQL, "@")+1, tokenName)
	case "cte":
		want = fmt.Sprintf("syntax error: :1:%d: expected token: (, but: <ident> (and 1 other error)", strings.Index(c.SQL, "WITH t")+6)
	default:
		t.Fatalf("unknown rejection %q", c.Memefish)
	}
	stmt, err := memefish.ParseStatement("", c.SQL)
	if err == nil || err.Error() != want || stmt == nil {
		t.Fatalf("%s: got %T with %v, want recovery with %s", c.SQL, stmt, err, want)
	}
	for n := range ast.Preorder(stmt) {
		if bad, ok := n.(*ast.BadExpr); ok && bad.BadNode != nil {
			return
		}
	}
	t.Fatalf("expected a recovered BadExpr for %s", c.SQL)
}

func parse(t *testing.T, sql string) ast.Statement {
	t.Helper()
	stmt, err := memefish.ParseStatement("", sql)
	if err != nil || stmt == nil {
		t.Fatalf("%s: got %T with %v", sql, stmt, err)
	}
	for n := range ast.Preorder(stmt) {
		if _, bad := n.(*ast.BadNode); bad {
			t.Fatalf("unexpected error recovery for %s", sql)
		}
	}
	return stmt
}

func roundTrip(t *testing.T, sql string) ast.Statement {
	t.Helper()
	first := parse(t, sql)
	rendered := first.SQL()
	second := parse(t, rendered)
	if again := second.SQL(); again != rendered {
		t.Fatalf("unstable SQL: %q -> %q", rendered, again)
	}
	// Formatting moves tokens. Presence of optional punctuation still matters.
	positions := cmp.Comparer(func(a, b token.Pos) bool {
		return (a == token.InvalidPos) == (b == token.InvalidPos)
	})
	if diff := cmp.Diff(first, second, positions); diff != "" {
		t.Fatalf("AST changed after rendering %q (-original +reparsed):\n%s", rendered, diff)
	}
	return first
}

func checkPredicate(t *testing.T, sql string, stmt ast.Statement) {
	t.Helper()
	count := 0
	for n := range ast.Preorder(stmt) {
		switch expr := n.(type) {
		case *ast.InExpr:
			count++
			if expr.Not != strings.Contains(sql, " NOT IN ") || expr.Right == nil {
				t.Fatalf("incorrect IN predicate in %s", sql)
			}
		case *ast.ExistsSubQuery:
			count++
			if (expr.Hint != nil) != strings.Contains(sql, "@{") ||
				(expr.Hint != nil && !strings.Contains(sql, "EXISTS "+expr.Hint.SQL()+" ")) {
				t.Fatalf("missing or changed EXISTS hint in %s", sql)
			}
		}
	}
	if count != 1 || strings.Contains(sql, "NOT EXISTS") != strings.Contains(stmt.SQL(), "NOT EXISTS") {
		t.Fatalf("incorrect membership predicate: %s -> %s", sql, stmt.SQL())
	}
}
