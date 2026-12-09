package rollout

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/stretchr/testify/require"
)

func TestSQLiteShutdownWaitsForPoolBeforeReleasingLock(t *testing.T) {
	directory, lock, err := privateDirectory(t.TempDir())
	require.NoError(t, err)
	defer func() { _ = lock.Close() }()
	dataSource := filepath.Join(directory, "rollouts.sqlite")
	sqlite, err := sql.Open("sqlite", dataSource)
	require.NoError(t, err)
	defer func() { _ = sqlite.Close() }()
	release := make(chan struct{})
	releaseClose := sync.OnceFunc(func() { close(release) })
	connector := &sqliteShutdownConnector{sqlite.Driver(), dataSource, make(chan struct{}), release}
	engine := &Engine{db: sql.OpenDB(connector), lock: lock}
	engine.db.SetMaxOpenConns(1)
	defer func() { _ = engine.db.Close() }()
	defer releaseClose()
	engine.durable, err = dbos.NewContext(t.Context(), dbos.Config{
		AppName: "rollout-shutdown-test", SQLiteSystemDB: engine.db,
		Logger: slog.New(slog.DiscardHandler),
	})
	require.NoError(t, err)
	require.NoError(t, dbos.Launch(engine.durable))
	_, err = engine.db.ExecContext(t.Context(), `CREATE TABLE shutdown_probe (id INTEGER PRIMARY KEY); INSERT INTO shutdown_probe VALUES (1)`)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- engine.Close(ctx) }()
	select {
	case <-connector.closing:
	case err := <-done:
		t.Fatalf("shutdown returned before closing SQLite: %v", err)
	case <-ctx.Done():
		t.Fatal("shutdown did not reach SQLite close")
	}

	// Hold the real pool close past the former one-second DBOS timeout.
	timer := time.NewTimer(1200 * time.Millisecond)
	defer timer.Stop()
	select {
	case err := <-done:
		t.Fatalf("shutdown returned with the SQLite pool still closing: %v", err)
	case <-timer.C:
	}
	_, competingLock, err := privateDirectory(directory)
	if competingLock != nil {
		_ = competingLock.Close()
	}
	requireCode(t, err, "coordinator_busy")

	releaseClose()
	require.NoError(t, <-done)
	_, reopenedLock, err := privateDirectory(directory)
	require.NoError(t, err)
	defer func() { _ = reopenedLock.Close() }()
	var id int
	require.NoError(t, sqlite.QueryRowContext(t.Context(), `SELECT id FROM shutdown_probe`).Scan(&id))
	require.Equal(t, 1, id)
}

// database/sql waits for an io.Closer connector as the last step of pool Close.
// The registered SQLite driver handles all database operations.
type sqliteShutdownConnector struct {
	sqliteDriver driver.Driver
	dataSource   string
	closing      chan struct{}
	release      <-chan struct{}
}

func (c *sqliteShutdownConnector) Connect(context.Context) (driver.Conn, error) {
	return c.sqliteDriver.Open(c.dataSource)
}

func (c *sqliteShutdownConnector) Driver() driver.Driver { return c.sqliteDriver }

func (c *sqliteShutdownConnector) Close() error {
	close(c.closing)
	<-c.release
	return nil
}
