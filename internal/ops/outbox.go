// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package ops contains reusable operational maintenance helpers.
// +----------------------------------------------------------------------

// Package ops contains reusable operational maintenance helpers.
package ops

import (
	"context"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

// PurgeConsumerEvents removes processed/stale consumer idempotency rows.
func PurgeConsumerEvents(ctx context.Context, db core.Db, table string, days int) (int64, error) {
	if days <= 0 {
		days = 30
	}
	if ctx == nil {
		ctx = context.Background()
	}
	result, err := db.DB().ExecContext(ctx,
		"DELETE FROM "+table+
			" WHERE (status='processed' AND processed_at < DATE_SUB(NOW(), INTERVAL ? DAY))"+
			" OR (status='pending' AND updated_at < DATE_SUB(NOW(), INTERVAL ? DAY))",
		days, days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ReplayDead moves dead-letter events back to the outbox.
func ReplayDead(ctx context.Context, db core.Db, table, deadTable string, id int64, limit int) (int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if limit <= 0 {
		limit = 100
	}
	tx, err := db.DB().BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := "SELECT id, event_name, payload, occurred_at FROM " + deadTable
	args := make([]any, 0, 2)
	if id > 0 {
		query += " WHERE id = ?"
		args = append(args, id)
	}
	query += fmt.Sprintf(" ORDER BY failed_at LIMIT %d FOR UPDATE", limit)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type deadRow struct {
		id         int64
		name       string
		payload    []byte
		occurredAt time.Time
	}
	items := make([]deadRow, 0, limit)
	for rows.Next() {
		var item deadRow
		if err := rows.Scan(&item.id, &item.name, &item.payload, &item.occurredAt); err != nil {
			return 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(event_name, payload, occurred_at, attempts, last_error)
			VALUES (?, ?, ?, 0, NULL)`, table),
			item.name, string(item.payload), item.occurredAt); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+deadTable+" WHERE id=?", item.id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(items), nil
}
