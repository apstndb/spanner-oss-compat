package checks

import (
	"context"
	"fmt"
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
const emulatorParent = project + "/instances/compat"
const omniParent = "projects/default/instances/default"

func requireOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Only emit a result after its value and error assertions have passed.
// scripts/runtime_report.py requires one record per case, even for rejected reads.
func observe(id, format string, args ...any) {
	fmt.Printf("COMPAT\t%s\t%s\n", id, fmt.Sprintf(format, args...))
}

// Only the container started by scripts/runtime.sh should serve these clients.
// All fixture resources disappear with that container, including the shared
// Items database used by the separate historical client.
func TestRuntime(t *testing.T) {
	if testing.Short() {
		t.Skip("requires a local runtime fixture")
	}
	host, _, err := net.SplitHostPort(os.Getenv("SPANNER_EMULATOR_HOST"))
	if err != nil || host != "127.0.0.1" {
		t.Fatal("use make l2 or make l3 for local runtime tests")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Minute)
	defer cancel()
	var parent string
	switch os.Getenv("COMPAT_BACKEND") {
	case "emulator":
		createEmulatorInstance(t, ctx)
		parent = emulatorParent
	case "omni":
		parent = omniParent
	default:
		t.Fatal("use make l2 or make l3 to select a runtime")
	}

	admin, err := database.NewDatabaseAdminClient(ctx)
	requireOK(t, err)
	defer admin.Close()
	// A fresh single-server Omni already has an instance. ListDatabases
	// retries transient gRPC failures while the service starts.
	readyCtx, stop := context.WithTimeout(ctx, 3*time.Minute)
	defer stop()
	dbs := admin.ListDatabases(readyCtx, &dbpb.ListDatabasesRequest{Parent: parent})
	for {
		existing, err := dbs.Next()
		if err == iterator.Done {
			break
		}
		requireOK(t, err)
		t.Logf("Initial database %s state=%s", existing.Name, existing.State)
		if parent != omniParent || existing.Name != omniParent+"/databases/spanner-info" {
			t.Fatalf("unexpected pre-existing database %q", existing.Name)
		}
	}
	stop()
	t.Logf("ListDatabases confirmed a fresh catalog at %s", parent)
	server := fixture{admin: admin, parent: parent}
	t.Run("sqlc", func(t *testing.T) {
		testSQLC(t, ctx, server.createDB(t, ctx, "sqlctest", nil), parent == omniParent)
	})
	t.Run("yo", func(t *testing.T) {
		testYO(t, ctx, server)
	})
}

func createEmulatorInstance(t *testing.T, ctx context.Context) {
	t.Helper()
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
			Name: emulatorParent, DisplayName: "compat", Config: project + "/instanceConfigs/emulator-config", NodeCount: 1,
		},
	})
	requireOK(t, err)
	_, err = op.Wait(ctx)
	requireOK(t, err)
}

type fixture struct {
	admin  *database.DatabaseAdminClient
	parent string
}

func (f fixture) createDB(t *testing.T, ctx context.Context, id string, ddl []string) string {
	t.Helper()
	op, err := f.admin.CreateDatabase(ctx, &dbpb.CreateDatabaseRequest{
		Parent: f.parent, CreateStatement: "CREATE DATABASE `" + id + "`",
		DatabaseDialect: dbpb.DatabaseDialect_GOOGLE_STANDARD_SQL, ExtraStatements: ddl,
	})
	requireOK(t, err)
	db, err := op.Wait(ctx)
	requireOK(t, err)
	if db.Name != f.parent+"/databases/"+id {
		t.Fatalf("unexpected database %q", db.Name)
	}
	// Retain only the database used by the historical client between cases.
	if id != "items" {
		t.Cleanup(func() {
			requireOK(t, f.admin.DropDatabase(ctx, &dbpb.DropDatabaseRequest{Database: db.Name}))
		})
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
