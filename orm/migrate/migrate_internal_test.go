// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：migrate_internal_test.go
// +----------------------------------------------------------------------

package migrate

import (
	"strings"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	script := `
-- comment; not split
CREATE TABLE demo (id INT, name VARCHAR(20) DEFAULT 'a;b');
# another comment;
INSERT INTO demo VALUES (1, 'x'), (2, "y;z");
/* block; comment */
ALTER TABLE demo ADD COLUMN ` + "`status`" + ` VARCHAR(8);
`
	statements := splitStatements(script)
	if len(statements) != 3 {
		t.Fatalf("len = %d: %#v", len(statements), statements)
	}
	if statements[0] != "CREATE TABLE demo (id INT, name VARCHAR(20) DEFAULT 'a;b')" {
		t.Fatalf("stmt0 = %q", statements[0])
	}
	if statements[1] != `INSERT INTO demo VALUES (1, 'x'), (2, "y;z")` {
		t.Fatalf("stmt1 = %q", statements[1])
	}
	if statements[2] != "ALTER TABLE demo ADD COLUMN `status` VARCHAR(8)" {
		t.Fatalf("stmt2 = %q", statements[2])
	}
}

func TestSplitStatementsDollarQuote(t *testing.T) {
	script := `
CREATE FUNCTION demo() RETURNS void AS $$
BEGIN
    PERFORM 1;
END;
$$ LANGUAGE plpgsql;
SELECT $tag$hello;world$tag$;
`
	statements := splitStatements(script)
	if len(statements) != 2 {
		t.Fatalf("len = %d: %#v", len(statements), statements)
	}
	if !strings.Contains(statements[0], "PERFORM 1;") {
		t.Fatalf("function body lost: %q", statements[0])
	}
	if statements[1] != "SELECT $tag$hello;world$tag$" {
		t.Fatalf("stmt1 = %q", statements[1])
	}
}
