// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command transaction middleware tests
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/internal/db/memory"
)

func TestTransactionMiddlewareRollback(t *testing.T) {
	db, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DB().Exec(`CREATE TABLE tx_test (id INTEGER PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	dispatcher := NewDispatcher(TransactionMiddleware(db))
	wantErr := errors.New("rollback")
	if err := dispatcher.Register("test.command", HandlerFunc(func(ctx context.Context, _ Command) error {
		tx, ok := TxFromContext(ctx)
		if !ok {
			t.Fatal("transaction not found in context")
		}
		if _, err := tx.Table("tx_test").Insert(map[string]any{"id": 1, "value": "x"}); err != nil {
			return err
		}
		return wantErr
	})); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Dispatch(context.Background(), testCommand{}); !errors.Is(err, wantErr) {
		t.Fatalf("dispatch err=%v", err)
	}
	var count int
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM tx_test`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("transaction was not rolled back, count=%d", count)
	}
}
