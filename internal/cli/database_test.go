package cli

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"sync/atomic"
	"testing"

	_ "modernc.org/sqlite"

	"bento/core/protocol"
	"bento/internal/app"
	"bento/internal/database"
	"bento/internal/logx"
)

var cliDatabaseSequence atomic.Int64

func seedCLIDatabase(t *testing.T, statements ...string) string {
	t.Helper()
	dsn := "file:bento_cli_" + strconv.FormatInt(cliDatabaseSequence.Add(1), 10) + "?mode=memory&cache=shared"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open seed database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	for _, statement := range statements {
		if _, err := db.ExecContext(context.Background(), statement); err != nil {
			t.Fatalf("seed database: %v", err)
		}
	}
	return dsn
}

func runCLIJSON(t *testing.T, r *Runner, args ...string) protocol.Response {
	t.Helper()
	var stdout, stderr bytes.Buffer
	r.stdout = &stdout
	r.stderr = &stderr
	code := r.Run(context.Background(), append(args, "--json"))
	if code != 0 {
		t.Fatalf("%v exit code = %d, stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
	}
	var response protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("%v JSON: %v", args, err)
	}
	if !response.OK {
		t.Fatalf("%v response = %+v", args, response)
	}
	return response
}

func decodeCLIResult(t *testing.T, response protocol.Response, out any) {
	t.Helper()
	data, err := json.Marshal(response.Result)
	if err != nil {
		t.Fatalf("encode result: %v", err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("decode result: %v", err)
	}
}

func fieldNumber(t *testing.T, record database.Record, name string) int {
	t.Helper()
	for _, field := range record.Fields {
		if field.Name != name {
			continue
		}
		switch value := field.Value.(type) {
		case float64:
			return int(value)
		case int64:
			return int(value)
		case int:
			return value
		default:
			t.Fatalf("field %s value = %#v", name, field.Value)
		}
	}
	t.Fatalf("field %s not found in %#v", name, record.Fields)
	return 0
}

func TestDatabaseRecordWriteCommands(t *testing.T) {
	dsn := seedCLIDatabase(t, `CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER)`)
	a := app.New(fixedClock(), logx.Nop{})
	r := New(a.Transport(), &bytes.Buffer{}, &bytes.Buffer{})

	runCLIJSON(t, r, "database", "connect", dsn, "--engine", "sqlite", "--mode", "managed")

	var inserted database.Record
	decodeCLIResult(t, runCLIJSON(t, r,
		"database", "records", "insert", "people",
		"id=1", "name=Ada Lovelace", "age=36",
	), &inserted)
	if got := fieldNumber(t, inserted, "age"); got != 36 {
		t.Fatalf("inserted age = %d", got)
	}

	var updated int
	decodeCLIResult(t, runCLIJSON(t, r,
		"database", "records", "update", "people",
		"id=1", "--set", "age=37", "--set", "name=Grace Hopper",
	), &updated)
	if updated != 1 {
		t.Fatalf("updated rows = %d", updated)
	}

	var records database.ResultSet
	decodeCLIResult(t, runCLIJSON(t, r, "database", "records", "list", "people"), &records)
	if len(records.Records) != 1 {
		t.Fatalf("listed records = %#v", records.Records)
	}
	if got := fieldNumber(t, records.Records[0], "age"); got != 37 {
		t.Fatalf("updated age = %d", got)
	}

	var deleted int
	decodeCLIResult(t, runCLIJSON(t, r,
		"database", "records", "delete", "people", "id=1",
	), &deleted)
	if deleted != 1 {
		t.Fatalf("deleted rows = %d", deleted)
	}
}

func TestDatabaseTransactionCommand(t *testing.T) {
	dsn := seedCLIDatabase(t, `CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER)`)
	a := app.New(fixedClock(), logx.Nop{})
	r := New(a.Transport(), &bytes.Buffer{}, &bytes.Buffer{})

	runCLIJSON(t, r, "database", "connect", dsn, "--engine", "sqlite", "--mode", "managed")

	ops := []database.TxOp{
		{Kind: database.TxInsert, Table: "people", Fields: []database.Field{{Name: "id", Value: int64(1)}, {Name: "name", Value: "Ada"}}},
		{Kind: database.TxInsert, Table: "people", Fields: []database.Field{{Name: "id", Value: int64(2)}, {Name: "name", Value: "Grace"}}},
		{Kind: database.TxUpdate, Table: "people", Key: []database.Field{{Name: "id", Value: int64(2)}}, Changes: []database.Field{{Name: "age", Value: int64(45)}}},
	}
	payload, err := json.Marshal(ops)
	if err != nil {
		t.Fatalf("marshal ops: %v", err)
	}

	var committed struct{ Results []database.TxOpResult }
	decodeCLIResult(t, runCLIJSON(t, r, "database", "transaction", string(payload)), &committed)
	if len(committed.Results) != len(ops) {
		t.Fatalf("results = %#v", committed.Results)
	}
	if committed.Results[2].Kind != database.TxUpdate || committed.Results[2].Affected != 1 {
		t.Fatalf("update result = %#v", committed.Results[2])
	}

	var records database.ResultSet
	decodeCLIResult(t, runCLIJSON(t, r, "database", "records", "list", "people"), &records)
	if len(records.Records) != 2 {
		t.Fatalf("committed records = %#v", records.Records)
	}

	failing := []database.TxOp{
		{Kind: database.TxInsert, Table: "people", Fields: []database.Field{{Name: "id", Value: int64(3)}, {Name: "name", Value: "Rollback"}}},
		{Kind: database.TxDelete, Table: "missing", Key: []database.Field{{Name: "id", Value: int64(3)}}},
	}
	failingPayload, err := json.Marshal(failing)
	if err != nil {
		t.Fatalf("marshal failing ops: %v", err)
	}
	var stdout, stderr bytes.Buffer
	r.stdout = &stdout
	r.stderr = &stderr
	if code := r.Run(context.Background(), []string{"database", "transaction", string(failingPayload), "--json"}); code == 0 {
		t.Fatalf("failing transaction returned success: %s", stdout.String())
	}

	decodeCLIResult(t, runCLIJSON(t, r, "database", "records", "list", "people"), &records)
	if len(records.Records) != 2 {
		t.Fatalf("rollback leaked records: %#v", records.Records)
	}
}

func TestDatabaseEnginesCommand(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	r := New(a.Transport(), &bytes.Buffer{}, &bytes.Buffer{})

	var result struct{ Engines []database.Engine }
	decodeCLIResult(t, runCLIJSON(t, r, "database", "engines"), &result)
	byName := make(map[string]database.Engine, len(result.Engines))
	for _, engine := range result.Engines {
		byName[engine.Name] = engine
	}
	for _, name := range []string{"sqlite", "mysql"} {
		engine, ok := byName[name]
		if !ok {
			t.Fatalf("engine %q missing from %#v", name, result.Engines)
		}
		if !engine.Capabilities.Transactions {
			t.Fatalf("%s capabilities = %#v", name, engine.Capabilities)
		}
	}
}

func TestParseCLIValue(t *testing.T) {
	tests := []struct {
		raw  string
		want any
	}{
		{raw: "null", want: nil},
		{raw: "true", want: true},
		{raw: "false", want: false},
		{raw: "42", want: int64(42)},
		{raw: "1.5", want: 1.5},
		{raw: `"Ada Lovelace"`, want: "Ada Lovelace"},
		{raw: "Ada Lovelace", want: "Ada Lovelace"},
		{raw: "", want: ""},
	}
	for _, test := range tests {
		if got := parseCLIValue(test.raw); got != test.want {
			t.Fatalf("parseCLIValue(%q) = %#v, want %#v", test.raw, got, test.want)
		}
	}
}

func TestDatabaseRecordWriteCommandsRejectMissingKeyOrChanges(t *testing.T) {
	dsn := seedCLIDatabase(t, `CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`)
	a := app.New(fixedClock(), logx.Nop{})
	r := New(a.Transport(), &bytes.Buffer{}, &bytes.Buffer{})

	runCLIJSON(t, r, "database", "connect", dsn, "--engine", "sqlite", "--mode", "managed")

	for _, args := range [][]string{
		{"database", "records", "update", "people", "--set", "name=Ada"},
		{"database", "records", "update", "people", "id=1"},
		{"database", "records", "delete", "people"},
	} {
		var stdout, stderr bytes.Buffer
		r.stdout = &stdout
		r.stderr = &stderr
		if code := r.Run(context.Background(), append(args, "--json")); code == 0 {
			t.Fatalf("%v returned success, stderr=%q", args, stderr.String())
		}
	}
}
