// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：dialect_test.go
// +----------------------------------------------------------------------

package dbkit

import "testing"

func TestDialectQuoting(t *testing.T) {
	cases := []struct {
		dialect Dialect
		name    string
		want    string
	}{
		{MySQLDialect{}, "a`b", "`a``b`"},
		{PostgresDialect{}, `a"b`, `"a""b"`},
		{SQLiteDialect{}, "a", `"a"`},
		{SQLServerDialect{}, "a]b", "[a]]b]"},
	}
	for _, test := range cases {
		if got := test.dialect.Quote(test.name); got != test.want {
			t.Errorf("%s Quote(%q) = %q, want %q", test.dialect.Name(), test.name, got, test.want)
		}
	}
}

func TestRebind(t *testing.T) {
	query := `SELECT * FROM t WHERE a=? AND b='?' AND c="?"`
	postgres, err := Rebind(query, PostgresDialect{})
	if err != nil {
		t.Fatal(err)
	}
	if postgres != `SELECT * FROM t WHERE a=$1 AND b='?' AND c="?"` {
		t.Fatalf("postgres = %s", postgres)
	}
	sqlserver, err := Rebind(query, SQLServerDialect{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlserver != `SELECT * FROM t WHERE a=@p1 AND b='?' AND c="?"` {
		t.Fatalf("sqlserver = %s", sqlserver)
	}
	if mysql, err := Rebind(query, MySQLDialect{}); err != nil || mysql != query {
		t.Fatalf("mysql=%s err=%v", mysql, err)
	}
}

func TestMetadataQueries(t *testing.T) {
	cases := []struct {
		dialect Dialect
		args    int
	}{
		{MySQLDialect{}, 6},
		{PostgresDialect{}, 2},
		{SQLiteDialect{}, 2},
		{SQLServerDialect{}, 2},
	}
	for _, test := range cases {
		query, args := test.dialect.MetadataQuery("public", "tasks")
		if query == "" || len(args) != test.args {
			t.Errorf("%s metadata query/args invalid: %d", test.dialect.Name(), len(args))
		}
	}
}

func TestPaginationPlans(t *testing.T) {
	plan, err := (MySQLDialect{}).Paginate(10, 20, false, false)
	if err != nil || plan.Prepared != "LIMIT ? OFFSET ?" || len(plan.Args) != 2 {
		t.Fatalf("mysql plan = %+v err=%v", plan, err)
	}
	if _, err := (SQLServerDialect{}).Paginate(10, 0, false, false); err == nil {
		t.Fatal("sqlserver must require ORDER BY")
	}
	plan, err = (SQLServerDialect{}).Paginate(10, 20, true, false)
	if err != nil || plan.Prepared != "OFFSET ? ROWS FETCH NEXT ? ROWS ONLY" {
		t.Fatalf("sqlserver plan = %+v err=%v", plan, err)
	}
}

func TestCapabilities(t *testing.T) {
	if !(PostgresDialect{}).Capabilities().Returning {
		t.Fatal("postgres should support returning")
	}
	if (MySQLDialect{}).Capabilities().Returning {
		t.Fatal("mysql should not report returning")
	}
	if (SQLiteDialect{}).Capabilities().DeleteLimit {
		t.Fatal("sqlite delete limit must be opt-in")
	}
}
