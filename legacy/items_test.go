package legacy

import (
	"context"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/apstndb/spanner-oss-compat/legacy/gen/items"
	"google.golang.org/grpc/codes"
)

// This module uses yo v0.7.0's client independently of the v0.11.0 tests.
// The container runner leaves the seeded Items database available for this step.
func TestHistoricalReader(t *testing.T) {
	if testing.Short() {
		t.Skip("requires a local runtime fixture")
	}
	host, _, err := net.SplitHostPort(os.Getenv("SPANNER_EMULATOR_HOST"))
	if err != nil || host != "127.0.0.1" {
		t.Fatal("use make l2 or make l3 for local runtime tests")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var parent string
	switch os.Getenv("COMPAT_BACKEND") {
	case "emulator":
		parent = "projects/oss-compat/instances/compat"
	case "omni":
		parent = "projects/default/instances/default"
	default:
		t.Fatal("use make l2 or make l3 to select a runtime")
	}
	// See DESIGN.md, Upstream constraints & workarounds. Session setup
	// can fail before the generated reader gets any rows to decode.
	const setting = "GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS"
	if _, set := os.LookupEnv(setting); set {
		t.Fatalf("the runtime launcher must unset %s", setting)
	}
	for _, mode := range []string{"unset", "false", "true"} {
		t.Run("multiplexed="+mode, func(t *testing.T) {
			if mode != "unset" {
				t.Setenv(setting, mode)
			}
			readItems(t, ctx, parent, mode)
		})
	}
}

func readItems(t *testing.T, ctx context.Context, parent, mode string) {
	c, err := spanner.NewClientWithConfig(ctx, parent+"/databases/items", spanner.ClientConfig{DisableNativeMetrics: true})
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
			id := fmt.Sprintf("legacy/multiplexed=%s/%s", mode, tc.name)
			if mode != "true" && os.Getenv("COMPAT_BACKEND") == "omni" {
				if len(records) != 0 || spanner.ErrCode(err) != codes.InvalidArgument ||
					!strings.Contains(spanner.ErrDesc(err), "Only Multiplexed sessions are supported") {
					t.Fatalf("expected a non-multiplexed session rejection, got %v and %v", records, err)
				}
				fmt.Printf("COMPAT\t%s\t%s (session)\n", id, spanner.ErrCode(err))
				return
			}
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
			fmt.Printf("COMPAT\t%s\t%d rows\n", id, len(records))
		})
	}
}
