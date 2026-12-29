package checks

import (
	"context"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	dbpb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	ipb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
)

const project = "projects/oss-compat"
const parent = project + "/instances/compat"

func requireOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Only the container started by scripts/emulator.sh should serve these clients.
// All fixture resources disappear with that container, including the shared
// Items database used by the separate historical client.
func TestEmulator(t *testing.T) {
	if testing.Short() {
		t.Skip("requires the emulator fixture")
	}
	host, _, err := net.SplitHostPort(os.Getenv("SPANNER_EMULATOR_HOST"))
	if err != nil || host != "127.0.0.1" {
		t.Fatal("use make l2 to run against the local emulator")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	instances, err := instance.NewInstanceAdminClient(ctx)
	requireOK(t, err)
	defer instances.Close()

	// A published Docker port can accept connections before the admin service
	// is ready. ListInstances retries transient errors in this pinned client.
	// Only proceed on an empty result from the fresh emulator.
	readyCtx, stop := context.WithTimeout(ctx, time.Minute)
	_, err = instances.ListInstances(readyCtx, &ipb.ListInstancesRequest{Parent: project, PageSize: 1}).Next()
	stop()
	if err == nil {
		t.Fatal("expected a fresh emulator with no instances")
	}
	if err != iterator.Done {
		t.Fatalf("emulator readiness check failed: %v", err)
	}
	t.Log("Emulator ListInstances confirmed a fresh instance catalog")
	op, err := instances.CreateInstance(ctx, &ipb.CreateInstanceRequest{
		Parent: project, InstanceId: "compat", Instance: &ipb.Instance{
			Name: parent, DisplayName: "compat", Config: project + "/instanceConfigs/emulator-config", NodeCount: 1,
		},
	})
	requireOK(t, err)
	_, err = op.Wait(ctx)
	requireOK(t, err)

	admin, err := database.NewDatabaseAdminClient(ctx)
	requireOK(t, err)
	defer admin.Close()
	t.Run("sqlc", func(t *testing.T) {
		testSQLC(t, ctx, createDB(t, ctx, admin, "sqlctest", nil))
	})
	t.Run("yo", func(t *testing.T) {
		testYO(t, ctx, admin)
	})
}

func createDB(t *testing.T, ctx context.Context, admin *database.DatabaseAdminClient, id string, ddl []string) string {
	t.Helper()
	op, err := admin.CreateDatabase(ctx, &dbpb.CreateDatabaseRequest{
		Parent: parent, CreateStatement: "CREATE DATABASE `" + id + "`",
		DatabaseDialect: dbpb.DatabaseDialect_GOOGLE_STANDARD_SQL, ExtraStatements: ddl,
	})
	requireOK(t, err)
	db, err := op.Wait(ctx)
	requireOK(t, err)
	if db.Name != parent+"/databases/"+id {
		t.Fatalf("unexpected database %q", db.Name)
	}
	return db.Name
}

func client(t *testing.T, ctx context.Context, name string) *spanner.Client {
	t.Helper()
	c, err := spanner.NewClientWithConfig(ctx, name, spanner.ClientConfig{DisableNativeMetrics: true},
		option.WithGRPCDialOption(grpc.WithChainStreamInterceptor(observeRead)))
	requireOK(t, err)
	t.Cleanup(c.Close)
	return c
}

// Each yo input contains exactly one table and one index, with no literal semicolons.
func ddl(t *testing.T, tc testcase) []string {
	t.Helper()
	data, err := os.ReadFile("../cases/yo/ddl/" + tc.Case + ".sql")
	requireOK(t, err)
	parts := strings.Split(strings.TrimSpace(string(data)), ";")
	if len(parts) != 3 || parts[2] != "" || !strings.HasPrefix(parts[0], "CREATE TABLE "+tc.Table+" (") ||
		!strings.HasPrefix(strings.TrimSpace(parts[1]), "CREATE INDEX "+tc.Index+" ON "+tc.Table) {
		t.Fatalf("unexpected fixture for %s", tc.Case)
	}
	return []string{parts[0], strings.TrimSpace(parts[1])}
}
