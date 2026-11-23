//go:build integration

// Proves River is wired to its dedicated `jobs` schema: with river.Config.Schema
// = RiverSchema, a client Insert must land in jobs.river_job (the schema the
// ..._move_river_tables_to_jobs_schema migration relocates the tables into), and
// public.river_job must no longer exist.
package jobs

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/require"

	appdb "maagi/internal/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

type schemaProbeArgs struct{}

func (schemaProbeArgs) Kind() string { return "river_schema_probe" }

type schemaProbeWorker struct {
	river.WorkerDefaults[schemaProbeArgs]
}

func (*schemaProbeWorker) Work(context.Context, *river.Job[schemaProbeArgs]) error { return nil }

func TestRiverUsesJobsSchemaIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := sit.SetupTestDatabase(ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	rawDB := testDB.SQL
	require.NoError(t, appdb.NewGooseMigrator(rawDB, nil).Up(), "run embedded migrations (moves river tables into jobs)")

	pool, err := pgxpool.New(ctx, testDB.DSN)
	require.NoError(t, err)
	defer pool.Close()

	workers := river.NewWorkers()
	river.AddWorker(workers, &schemaProbeWorker{})
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema:  RiverSchema,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 1}},
		Workers: workers,
	})
	require.NoError(t, err)

	// Enqueue a job — River must resolve river_job in the `jobs` schema.
	res, err := client.Insert(ctx, schemaProbeArgs{}, nil)
	require.NoError(t, err, "River Insert must succeed against the jobs schema")
	require.NotNil(t, res)

	var n int
	require.NoError(t, pool.QueryRow(ctx, "SELECT count(*) FROM jobs.river_job").Scan(&n))
	require.Equal(t, 1, n, "the inserted job must land in jobs.river_job")

	var publicExists bool
	require.NoError(t, pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name='river_job')").
		Scan(&publicExists))
	require.False(t, publicExists, "river_job must no longer exist in public (moved to jobs)")
}
