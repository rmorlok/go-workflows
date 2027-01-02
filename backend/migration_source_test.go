package backend_test

import (
	"database/sql"
	"io/fs"
	"testing"

	"github.com/cschleiden/go-workflows/backend/postgres"
	"github.com/cschleiden/go-workflows/backend/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/stretchr/testify/require"
)

func TestMigrationSource(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source func(string) (fs.FS, error)
		quote  string
	}{
		{"postgres", postgres.MigrationSource, `"`},
		{"sqlite", sqlite.MigrationSource, "`"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Reject unsafe prefixes before handing a source to the runner.
			_, err := tc.source("bad-prefix")
			require.Error(t, err)

			for _, prefix := range []string{"", "gw_"} {
				// External runners must be able to discover migrations at the root.
				files, err := tc.source(prefix)
				require.NoError(t, err)
				driver, err := iofs.New(files, ".")
				require.NoError(t, err)
				first, err := driver.First()
				require.NoError(t, err)
				require.Equal(t, uint(1), first)
				require.NoError(t, driver.Close())

				// Both directions use the backend's quoting, including for indexes.
				for _, direction := range []string{"up", "down"} {
					data, err := fs.ReadFile(files, "000001_initial."+direction+".sql")
					require.NoError(t, err)
					require.Contains(t, string(data), tc.quote+prefix+"instances"+tc.quote)
					if direction == "up" {
						require.Contains(t, string(data), tc.quote+prefix+"idx_instances_")
						require.NotContains(t, string(data), "DROP TABLE")
					}
				}

				// Render every version to catch missing template variables.
				entries, err := fs.ReadDir(files, ".")
				require.NoError(t, err)
				for _, entry := range entries {
					data, err := fs.ReadFile(files, entry.Name())
					require.NoError(t, err)
					require.NotContains(t, string(data), "{{")
				}
			}
		})
	}
}

// TestSqliteMigrationRoundTrip runs the exported files as an external runner
// would, including an upgrade from a database written by a different driver.
func TestSqliteMigrationRoundTrip(t *testing.T) {
	files, err := sqlite.MigrationSource("gw_")
	require.NoError(t, err)
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)

	apply := func(name string) {
		t.Helper()
		data, err := fs.ReadFile(files, name)
		require.NoError(t, err)
		_, err = db.ExecContext(t.Context(), string(data))
		require.NoError(t, err, name)
	}

	// Keep an execution across the driver transition and index creation.
	apply("000001_initial.up.sql")
	apply("000002_add_attributes_table.up.sql")
	apply("000003_AddQueue.up.sql")
	_, err = db.Exec("INSERT INTO gw_instances (id, execution_id, state, locked_until) VALUES ('one','run',0,'2026-12-26 08:57:21.123456 -0600 CST m=+1.234567')")
	require.NoError(t, err)
	apply("000004_normalize_timestamps.up.sql")
	apply("000005_one_active_instance.up.sql")
	var stored string
	require.NoError(t, db.QueryRow("SELECT CAST(locked_until AS TEXT) FROM gw_instances").Scan(&stored))
	require.Equal(t, "2026-12-26 08:57:21.123456-06:00", stored)
	_, err = db.Exec("INSERT INTO gw_instances (id, execution_id, state) VALUES ('one','other',0)")
	require.ErrorContains(t, err, "UNIQUE constraint failed")

	// The queue indexes must go before either queue column can be removed.
	apply("000005_one_active_instance.down.sql")
	apply("000004_normalize_timestamps.down.sql")
	apply("000003_AddQueue.down.sql")
	apply("000002_add_attributes_table.down.sql")
	apply("000001_initial.down.sql")
	var count int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name LIKE 'gw_%'").Scan(&count))
	require.Zero(t, count)
}
