package migrate

import "testing"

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
