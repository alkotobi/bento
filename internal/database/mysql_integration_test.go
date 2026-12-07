//go:build integration

package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"
)

// mysqlDBSeq makes each conformance connection use a distinct scratch database
// so subtests never observe each other's rows.
var mysqlDBSeq int64

// openMySQLConformance creates a fresh database, seeds the conformance table, and
// returns a connection to it. It requires BENTO_MYSQL_DSN (e.g.
// "root:password@tcp(127.0.0.1:3306)/") and is only compiled under the
// `integration` build tag, keeping unit tests network-free.
func openMySQLConformance(t *testing.T, mode OperatingMode) Connection {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("BENTO_MYSQL_DSN"))
	if dsn == "" {
		t.Skip("set BENTO_MYSQL_DSN to run MySQL integration tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse BENTO_MYSQL_DSN: %v", err)
	}
	name := fmt.Sprintf("bento_conf_%d_%d", os.Getpid(), atomic.AddInt64(&mysqlDBSeq, 1))

	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatalf("open MySQL admin: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if _, err := admin.ExecContext(context.Background(), "CREATE DATABASE "+quoteMySQLIdentifier(name)); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.ExecContext(context.Background(), "DROP DATABASE IF EXISTS "+quoteMySQLIdentifier(name))
	})

	connCfg := *cfg
	connCfg.DBName = name
	p := NewMySQLProvider()
	c, err := p.Open(context.Background(), Config{DSN: connCfg.FormatDSN(), Mode: mode})
	if err != nil {
		t.Fatalf("Open MySQL: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })

	mysqlConn := c.(*mysqlConnection)
	if _, err := mysqlConn.db.ExecContext(context.Background(),
		"CREATE TABLE people (id INT PRIMARY KEY, name VARCHAR(255) NOT NULL, age INT)"); err != nil {
		t.Fatalf("create conformance table: %v", err)
	}
	return c
}

// TestMySQLProviderConformance runs the shared provider contract against a live
// MySQL server.
func TestMySQLProviderConformance(t *testing.T) {
	runProviderConformance(t, openMySQLConformance)
}
