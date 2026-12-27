// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: db internal edge coverage
// +----------------------------------------------------------------------
package internal

import "testing"

func TestTypeGroupHelpers(t *testing.T) {
	cases := []struct {
		name     string
		integral bool
		stringy  bool
		numeric  bool
	}{
		{"int", true, false, true},
		{"INTEGER", true, false, true},
		{"varchar", false, true, false},
		{"decimal", false, false, true},
		{"datetime", false, false, false},
		{"unknown", false, false, false},
	}
	for _, tc := range cases {
		if got := IsIntegral(tc.name); got != tc.integral {
			t.Fatalf("IsIntegral(%q) = %v", tc.name, got)
		}
		if got := IsString(tc.name); got != tc.stringy {
			t.Fatalf("IsString(%q) = %v", tc.name, got)
		}
		if got := IsNumeric(tc.name); got != tc.numeric {
			t.Fatalf("IsNumeric(%q) = %v", tc.name, got)
		}
	}
	if got := GetTypeGroup("unknown"); got != GroupOther {
		t.Fatalf("unknown group = %v", got)
	}
}

func TestParseMysqlDSN(t *testing.T) {
	user, password, host, port, dbname, params, err := ParseMysqlDSN("user:pass@tcp(127.0.0.1:3306)/db?charset=utf8mb4&timeout=5s")
	if err != nil {
		t.Fatalf("ParseMysqlDSN: %v", err)
	}
	if user != "user" || password != "pass" || host != "127.0.0.1" || port != "3306" || dbname != "db" {
		t.Fatalf("parsed = %q %q %q %q %q", user, password, host, port, dbname)
	}
	if params["charset"] != "utf8mb4" || params["timeout"] != "5s" {
		t.Fatalf("params = %v", params)
	}
	if _, _, _, _, _, _, err := ParseMysqlDSN("not a dsn"); err == nil {
		t.Fatal("invalid DSN should fail")
	}
	if parsed := parseParams("a=1&flag&&b="); parsed["a"] != "1" || parsed["flag"] != "" || parsed["b"] != "" {
		t.Fatalf("parseParams = %v", parsed)
	}
}

func TestTableInfoHelpers(t *testing.T) {
	info := TableInfo{Name: "t", Pid: "id,uid", Columns: []TableColumns{
		{Name: "id", Type: "int", IsPk: true},
		{Name: "uid", Type: "uuid", IsId: true},
		{Name: "title", Type: "varchar", Leng: 64},
	}}
	if !info.IsPid("id") || !info.IsPid("uid") || info.IsPid("missing") {
		t.Fatal("IsPid behavior mismatch")
	}
	if !info.HasUid() {
		t.Fatal("uid should resolve")
	}
	if got := info.Column(); got != "id,uid,title" {
		t.Fatalf("Column = %q", got)
	}
	if typ, ok := info.ColumnType("title"); !ok || typ != "varchar" {
		t.Fatalf("ColumnType = %q %v", typ, ok)
	}
	if _, ok := info.ColumnType("missing"); ok {
		t.Fatal("missing column type should not resolve")
	}
}
