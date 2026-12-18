package sqlca

import (
	"strings"
	"testing"

	types2 "github.com/civet148/sqlca/v3/internal/types"
)

func newTestMasterEngine(t *testing.T) *Engine {
	t.Helper()
	e := &Engine{adapterType: types2.AdapterSqlx_MySQL}
	e.dsn = e.parseMysqlDSN(types2.AdapterSqlx_MySQL, "root:123456@tcp(127.0.0.1:3306)/test?charset=utf8mb4")
	e.dsn.Max = DefaultConnMax
	e.dsn.Idle = DefaultConnIdle
	return e
}

func TestBuildReplicaDSNFullUrl(t *testing.T) {
	e := newTestMasterEngine(t)
	p, err := e.buildReplicaDSN("mysql://replica_user:replica_pass@10.0.0.2:3307/replica_db?charset=utf8mb4&timeout=5s")
	if err != nil {
		t.Fatalf("buildReplicaDSN error: %v", err)
	}
	if p.DriverName != types2.DRIVER_NAME_MYSQL {
		t.Fatalf("unexpected driver name [%s]", p.DriverName)
	}
	if p.User != "replica_user" || p.Password != "replica_pass" {
		t.Fatalf("replica account not parsed: user [%s] password [%s]", p.User, p.Password)
	}
	if p.Host != "10.0.0.2:3307" || p.DB != "replica_db" {
		t.Fatalf("replica host/db not parsed: host [%s] db [%s]", p.Host, p.DB)
	}
	for _, expected := range []string{
		"replica_user:replica_pass@tcp(10.0.0.2:3307)/replica_db?",
		"charset=utf8mb4",
		"timeout=5s",
	} {
		if !strings.Contains(p.DSN, expected) {
			t.Fatalf("replica DSN [%s] does not contain [%s]", p.DSN, expected)
		}
	}
	if p.Max != e.dsn.Max || p.Idle != e.dsn.Idle {
		t.Fatalf("replica pool config not inherited: max [%d] idle [%d]", p.Max, p.Idle)
	}
	// master dsn should not be modified by full URL parsing
	if e.dsn.User != "root" || e.dsn.DB != "test" || e.strDatabaseName != "test" {
		t.Fatalf("master dsn modified: user [%s] db [%s] engine db [%s]", e.dsn.User, e.dsn.DB, e.strDatabaseName)
	}
}

func TestBuildReplicaDSNHostPortInheritsMaster(t *testing.T) {
	e := newTestMasterEngine(t)
	p, err := e.buildReplicaDSN("127.0.0.1:3307")
	if err != nil {
		t.Fatalf("buildReplicaDSN error: %v", err)
	}
	if p.User != "root" || p.Password != "123456" || p.DB != "test" {
		t.Fatalf("replica did not inherit master config: user [%s] password [%s] db [%s]", p.User, p.Password, p.DB)
	}
	if !strings.Contains(p.DSN, "root:123456@tcp(127.0.0.1:3307)/test?") {
		t.Fatalf("unexpected replica DSN [%s]", p.DSN)
	}
}

func TestBuildReplicaDSNErrors(t *testing.T) {
	e := newTestMasterEngine(t)
	for _, addr := range []string{
		"",
		"127.0.0.1",
		"unknown://root:123456@127.0.0.1:3306/test",
		"postgres://root:123456@127.0.0.1:5432/test",
	} {
		if _, err := e.buildReplicaDSN(addr); err == nil {
			t.Fatalf("expected error for replica address [%s]", addr)
		}
	}
}
