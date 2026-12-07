package database

import (
	"context"
	"testing"
)

func openSQLiteTestConnection(t *testing.T, cfg Config) Connection {
	t.Helper()
	p := NewSQLiteProvider()
	c, err := p.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open SQLite: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// openSQLiteConformance seeds the conformance table on a fresh SQLite database.
func openSQLiteConformance(t *testing.T, mode OperatingMode) Connection {
	c := openSQLiteTestConnection(t, Config{DSN: ":memory:", Mode: mode})
	sqlite := c.(*sqliteConnection)
	if _, err := sqlite.db.ExecContext(context.Background(),
		"CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER)"); err != nil {
		t.Fatalf("create table: %v", err)
	}
	return c
}

func TestSQLiteProviderConformance(t *testing.T) {
	runProviderConformance(t, openSQLiteConformance)
}

func TestSQLiteProviderRegistryAndPing(t *testing.T) {
	p := NewSQLiteProvider()
	r := NewRegistry()
	if err := r.Register(p); err != nil {
		t.Fatalf("Register SQLite: %v", err)
	}
	got, err := r.Get("sqlite")
	if err != nil || got != p {
		t.Fatalf("Get SQLite = %v, %v", got, err)
	}
	c, err := p.Open(context.Background(), Config{DSN: ":memory:", Mode: Managed})
	if err != nil {
		t.Fatalf("Open SQLite: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("Ping SQLite: %v", err)
	}
}
