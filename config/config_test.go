package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("MYSQL_DSN", "")
	t.Setenv("PG002_ADDR", "")
	if _, err := Load(); err == nil {
		t.Fatal("未设置 MYSQL_DSN 时应返回错误")
	}
	const dsn = "pg002@tcp(db:3306)/pg002?parseTime=true"
	t.Setenv("MYSQL_DSN", dsn)
	for _, tc := range []struct{ addr, want string }{
		{"", "127.0.0.1:8080"},
		{"0.0.0.0:8080", "0.0.0.0:8080"},
	} {
		t.Setenv("PG002_ADDR", tc.addr)
		cfg, err := Load()
		if err != nil || cfg.Addr != tc.want || cfg.MySQLDSN != dsn {
			t.Fatalf("预期监听 %s 并保留传入的 DSN，实际监听 %s，错误 %v", tc.want, cfg.Addr, err)
		}
	}
}
