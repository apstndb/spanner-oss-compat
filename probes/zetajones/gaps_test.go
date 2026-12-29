package zetajones_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sqlc-dev/zetajones/parser"
)

// These are direct parser controls only. See DESIGN.md, Upstream constraints
// & workarounds. No sqlc conversion or database runs on this corpus.
func TestParserCases(t *testing.T) {
	var data struct {
		Cases []struct {
			ID, SQL, Zetajones string
			Error              string `json:"zetajones_error"`
		}
	}
	readJSON(t, "../../cases/parser.json", &data)
	if len(data.Cases) != 100 {
		t.Fatalf("got %d parser cases, want 100", len(data.Cases))
	}
	for _, c := range data.Cases {
		t.Run(c.ID, func(t *testing.T) {
			nodes, err := parser.Parse(t.Context(), strings.NewReader(c.SQL))
			// Both ALTER and SELECT may leave a parsed prefix alongside
			// an error. Pin the diagnostic and the node independently.
			if c.Error != "" {
				if err == nil || err.Error() != c.Error {
					t.Fatalf("got %v, want %q for %s", err, c.Error, c.SQL)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if c.Zetajones == "reject" {
				if err == nil || len(nodes) != 0 {
					t.Fatalf("expected no statements and a diagnostic, got %d and %v", len(nodes), err)
				}
				return
			}
			if len(nodes) != 1 || nodes[0] == nil {
				t.Fatalf("got %d statements, want one %s", len(nodes), c.Zetajones)
			}
			if got := fmt.Sprintf("%T", nodes[0]); got != "*ast."+c.Zetajones {
				t.Errorf("got %s, want *ast.%s", got, c.Zetajones)
			}
		})
	}
}
