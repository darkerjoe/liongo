// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command transaction middleware and context helpers
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
)

type txKey struct{}

// WithTx attaches a transaction-aware DB to the command context.
func WithTx(ctx context.Context, tx core.Db) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, txKey{}, tx)
}

// TxFromContext returns the transaction attached by TransactionMiddleware.
func TxFromContext(ctx context.Context) (core.Db, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(txKey{}).(core.Db)
	return tx, ok && tx != nil
}

// TransactionMiddleware wraps the command handler in a database transaction.
// Handlers that need the transaction must use TxFromContext and must not open a
// nested transaction. RepositoryFactory recognizes a transaction-bound Db and
// reuses it.
func TransactionMiddleware(db core.Db) Middleware {
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, cmd Command) error {
			if db == nil {
				return errors.New("command: transaction db is nil")
			}
			return db.Transaction(func(tx core.Db) error {
				return next.Handle(WithTx(ctx, tx), cmd)
			})
		})
	}
}
