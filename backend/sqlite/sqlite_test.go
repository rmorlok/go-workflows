package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/backend/history"
	"github.com/cschleiden/go-workflows/backend/test"
	"github.com/cschleiden/go-workflows/core"
	"github.com/cschleiden/go-workflows/workflow"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func Test_SqliteBackend(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	test.BackendTest(t, func(options ...backend.BackendOption) test.TestBackend {
		// Disable sticky workflow behavior for the test execution
		return NewInMemoryBackend(WithBackendOptions(append(options, backend.WithStickyTimeout(0))...))
		// return NewSqliteBackend("test.sqlite", WithBackendOptions(append(options, backend.WithStickyTimeout(0))...))
	}, func(b test.TestBackend) {
		// Ensure we close the database so the next test will get a clean in-memory db
		require.NoError(t, b.(*sqliteBackend).Close())
	})
}

func Test_SqliteBackendWithCustomMigrationsTable(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+uuid.NewString()+"?mode=memory&cache=shared")
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec("PRAGMA journal_mode=WAL;")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)

	_, err = db.Exec("CREATE TABLE schema_migrations (version uint64, dirty bool)")
	require.NoError(t, err)
	_, err = db.Exec("CREATE UNIQUE INDEX version_unique ON schema_migrations (version)")
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO schema_migrations (version, dirty) VALUES (10, false)")
	require.NoError(t, err)

	backend := NewSqliteBackendWithDB(
		db,
		WithApplyMigrations(true),
		WithMigrationsTable("go_workflows_schema_migrations"),
	)
	defer backend.Close()

	_, err = db.Exec("SELECT 1 FROM instances LIMIT 1")
	require.NoError(t, err)

	var defaultVersion int
	err = db.QueryRow("SELECT version FROM schema_migrations").Scan(&defaultVersion)
	require.NoError(t, err)
	require.Equal(t, 10, defaultVersion)

	var workflowsVersion int
	err = db.QueryRow("SELECT version FROM go_workflows_schema_migrations").Scan(&workflowsVersion)
	require.NoError(t, err)
	require.Equal(t, 5, workflowsVersion)
}

func Test_SqliteBackendWithTablePrefix(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+uuid.NewString()+"?mode=memory&cache=shared")
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec("PRAGMA journal_mode=WAL;")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)

	_, err = db.Exec("CREATE TABLE schema_migrations (version uint64, dirty bool)")
	require.NoError(t, err)
	_, err = db.Exec("CREATE UNIQUE INDEX version_unique ON schema_migrations (version)")
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO schema_migrations (version, dirty) VALUES (10, false)")
	require.NoError(t, err)
	_, err = db.Exec("CREATE TABLE instances (id TEXT PRIMARY KEY)")
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO instances (id) VALUES ('host-instance')")
	require.NoError(t, err)

	b := NewSqliteBackendWithDB(
		db,
		WithApplyMigrations(true),
		WithTablePrefix("gw_"),
	)
	defer b.Close()

	_, err = db.Exec("SELECT 1 FROM gw_instances LIMIT 1")
	require.NoError(t, err)

	var hostInstance string
	err = db.QueryRow("SELECT id FROM instances").Scan(&hostInstance)
	require.NoError(t, err)
	require.Equal(t, "host-instance", hostInstance)

	var defaultVersion int
	err = db.QueryRow("SELECT version FROM schema_migrations").Scan(&defaultVersion)
	require.NoError(t, err)
	require.Equal(t, 10, defaultVersion)

	var workflowsVersion int
	err = db.QueryRow("SELECT version FROM gw_schema_migrations").Scan(&workflowsVersion)
	require.NoError(t, err)
	require.Equal(t, 5, workflowsVersion)

	assertTablePrefixBackendSmoke(t, b)
}

func assertTablePrefixBackendSmoke(t *testing.T, b backend.Backend) {
	t.Helper()

	ctx := context.Background()
	instance := core.NewWorkflowInstance(uuid.NewString(), uuid.NewString())
	err := b.CreateWorkflowInstance(
		ctx,
		instance,
		history.NewHistoryEvent(1, time.Now(), history.EventType_WorkflowExecutionStarted, &history.ExecutionStartedAttributes{
			Queue: workflow.QueueDefault,
		}),
	)
	require.NoError(t, err)

	task, err := b.GetWorkflowTask(ctx, []workflow.Queue{workflow.QueueDefault, core.QueueSystem})
	require.NoError(t, err)
	require.NotNil(t, task)
	require.Equal(t, instance.InstanceID, task.WorkflowInstance.InstanceID)

	err = b.CompleteWorkflowTask(ctx, task, core.WorkflowInstanceStateFinished, task.NewEvents, nil, nil, nil)
	require.NoError(t, err)

	state, err := b.GetWorkflowInstanceState(ctx, instance)
	require.NoError(t, err)
	require.Equal(t, core.WorkflowInstanceStateFinished, state)
}

func Test_EndToEndSqliteBackend(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	test.EndToEndBackendTest(t, func(options ...backend.BackendOption) test.TestBackend {
		// Disable sticky workflow behavior for the test execution
		return NewInMemoryBackend(WithBackendOptions(append(options, backend.WithStickyTimeout(0))...))
	}, func(b test.TestBackend) {
		// Ensure we close the database so the next test will get a clean in-memory db
		require.NoError(t, b.Close())
	})
}

func Test_SqliteBackend_WorkerName(t *testing.T) {
	t.Run("DefaultWorkerName", func(t *testing.T) {
		backend := NewInMemoryBackend()
		defer backend.Close()

		// The default worker name should be in the format "worker-<uuid>"
		require.Contains(t, backend.workerName, "worker-")
		require.Len(t, backend.workerName, 43) // "worker-" (7) + UUID (36)
	})

	t.Run("CustomWorkerName", func(t *testing.T) {
		customWorkerName := "test-worker-123"
		backend := NewInMemoryBackend(WithBackendOptions(backend.WithWorkerName(customWorkerName)))
		defer backend.Close()

		require.Equal(t, customWorkerName, backend.workerName)
	})

	t.Run("EmptyWorkerNameUsesDefault", func(t *testing.T) {
		backend := NewInMemoryBackend(WithBackendOptions(backend.WithWorkerName("")))
		defer backend.Close()

		// Empty worker name should fall back to UUID generation
		require.Contains(t, backend.workerName, "worker-")
		require.Len(t, backend.workerName, 43) // "worker-" (7) + UUID (36)
	})

	t.Run("CustomWorkerNameIsUsedInDatabase", func(t *testing.T) {
		customWorkerName := "integration-test-worker"
		backend := NewInMemoryBackend(WithBackendOptions(backend.WithWorkerName(customWorkerName)))
		defer backend.Close()

		// Verify the worker name is stored correctly
		require.Equal(t, customWorkerName, backend.workerName)
	})
}

func Test_SqliteBackendWithDB(t *testing.T) {
	t.Run("UsesProvidedConnection", func(t *testing.T) {
		// Create our own database connection
		db, err := sql.Open("sqlite", "file:testdb?mode=memory&cache=shared")
		require.NoError(t, err)
		defer db.Close()

		// Configure connection as recommended
		_, err = db.Exec("PRAGMA journal_mode=WAL;")
		require.NoError(t, err)
		_, err = db.Exec("PRAGMA busy_timeout = 5000;")
		require.NoError(t, err)
		db.SetMaxOpenConns(1)

		// Create backend with existing connection and apply migrations
		backend := NewSqliteBackendWithDB(db, WithApplyMigrations(true))

		// Verify the backend works
		require.NotNil(t, backend)
		require.Equal(t, db, backend.db)
		require.False(t, backend.ownsConnection)

		// Close backend - should NOT close our connection
		err = backend.Close()
		require.NoError(t, err)

		// Verify our connection is still usable
		err = db.Ping()
		require.NoError(t, err)
	})

	t.Run("MigrationsDisabledByDefault", func(t *testing.T) {
		db, err := sql.Open("sqlite", "file:testdb2?mode=memory&cache=shared")
		require.NoError(t, err)
		defer db.Close()

		db.SetMaxOpenConns(1)

		// Create backend without enabling migrations
		backend := NewSqliteBackendWithDB(db)
		defer backend.Close()

		// Tables should not exist since migrations weren't applied
		_, err = db.Exec("SELECT 1 FROM instances LIMIT 1")
		require.Error(t, err) // Table doesn't exist
	})

	t.Run("MigrationsCanBeEnabled", func(t *testing.T) {
		db, err := sql.Open("sqlite", "file:testdb3?mode=memory&cache=shared")
		require.NoError(t, err)
		defer db.Close()

		_, err = db.Exec("PRAGMA journal_mode=WAL;")
		require.NoError(t, err)
		db.SetMaxOpenConns(1)

		// Create backend with migrations enabled
		backend := NewSqliteBackendWithDB(db, WithApplyMigrations(true))
		defer backend.Close()

		// Tables should exist
		_, err = db.Exec("SELECT 1 FROM instances LIMIT 1")
		require.NoError(t, err)
	})
}

// TestSqliteActiveWorkflowInstance uses two connections to a real file so the
// pool's single-connection limit cannot serialize starts for us.
func TestSqliteActiveWorkflowInstance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "active.sqlite")
	first := NewSqliteBackend(path, WithTablePrefix("gw_"))
	defer first.Close()
	second := NewSqliteBackend(path, WithTablePrefix("gw_"), WithApplyMigrations(false))
	defer second.Close()

	test.ConcurrentWorkflowStarts(t, first, second)
	test.ActiveWorkflowInstance(t, first)
}
