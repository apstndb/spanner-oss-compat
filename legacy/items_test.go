package legacy

import (
	"context"
	"net"
	"os"
	"slices"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/apstndb/spanner-oss-compat/legacy/gen/items"
)

// This module uses yo v0.7.0's client independently of the v0.11.0 tests.
// The container runner leaves the seeded Items database available for this step.
func TestHistoricalReader(t *testing.T) {
	if testing.Short() {
		t.Skip("requires the emulator fixture")
	}
	host, _, err := net.SplitHostPort(os.Getenv("SPANNER_EMULATOR_HOST"))
	if err != nil || host != "127.0.0.1" {
		t.Fatal("use make l2 to run against the local emulator")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	c, err := spanner.NewClientWithConfig(ctx, "projects/oss-compat/instances/compat/databases/items", spanner.ClientConfig{DisableNativeMetrics: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	hit := spanner.Key{"item-b"}
	for _, tc := range []struct {
		name string
		key  spanner.KeySet
		want []string
	}{
		{"all", spanner.AllKeys(), []string{"p1/item-a", "p2/item-b", "p3/item-b", "p4/item-c"}},
		{"prefix", hit.AsPrefix(), []string{"p2/item-b", "p3/item-b"}},
		{"declared", hit, []string{"p2/item-b", "p3/item-b"}},
		{"missing", spanner.Key{"item-zzz"}.AsPrefix(), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := c.Single()
			defer tx.Close()
			records, err := items.ReadItemsByItemID(ctx, tx, tc.key)
			if err != nil {
				t.Fatal(err)
			}
			var values []string
			for _, r := range records {
				values = append(values, r.ParentID+"/"+r.ItemID)
			}
			slices.Sort(values)
			if !slices.Equal(values, tc.want) {
				t.Fatalf("got %v want %v", values, tc.want)
			}
		})
	}
}
