package infra

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
)

// OutboxMetrics outbox 运行指标
type OutboxMetrics struct {
	Pending      int64 `json:"pending"`
	Locked       int64 `json:"locked"`
	Dead         int64 `json:"dead"`
	OldestAgeSec int64 `json:"oldest_age_seconds"`
}

// Metrics 返回 outbox 指标
func Metrics(ctx context.Context, db core.Db, table, deadTable string) (OutboxMetrics, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var result OutboxMetrics
	var oldest sql.NullTime
	query := fmt.Sprintf(`SELECT
		COALESCE(SUM(published_at IS NULL), 0),
		COALESCE(SUM(published_at IS NULL AND locked_until > NOW()), 0),
		MIN(CASE WHEN published_at IS NULL THEN occurred_at END)
		FROM %s`, table)
	if err := db.DB().QueryRowContext(ctx, query).Scan(&result.Pending, &result.Locked, &oldest); err != nil {
		return result, err
	}
	if oldest.Valid {
		result.OldestAgeSec = int64(time.Since(oldest.Time).Seconds())
		if result.OldestAgeSec < 0 {
			result.OldestAgeSec = 0
		}
	}
	if deadTable != "" {
		if err := db.DB().QueryRowContext(ctx,
			"SELECT COUNT(*) FROM "+deadTable).Scan(&result.Dead); err != nil {
			return result, err
		}
	}
	return result, nil
}

// DBStatsPrometheus 返回数据库连接池指标
func DBStatsPrometheus(db core.Db) string {
	if db == nil || db.DB() == nil {
		return ""
	}
	stats := db.DB().Stats()
	var builder strings.Builder
	builder.WriteString("# HELP liongo_db_open_connections Open database connections\n")
	builder.WriteString("# TYPE liongo_db_open_connections gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_db_open_connections %d\n", stats.OpenConnections))
	builder.WriteString("# HELP liongo_db_in_use_connections Connections in use\n")
	builder.WriteString("# TYPE liongo_db_in_use_connections gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_db_in_use_connections %d\n", stats.InUse))
	builder.WriteString("# HELP liongo_db_idle_connections Idle connections\n")
	builder.WriteString("# TYPE liongo_db_idle_connections gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_db_idle_connections %d\n", stats.Idle))
	builder.WriteString("# HELP liongo_db_wait_count Total connection waits\n")
	builder.WriteString("# TYPE liongo_db_wait_count counter\n")
	builder.WriteString(fmt.Sprintf("liongo_db_wait_count %d\n", stats.WaitCount))
	builder.WriteString("# HELP liongo_db_wait_duration_seconds Total connection wait duration\n")
	builder.WriteString("# TYPE liongo_db_wait_duration_seconds counter\n")
	builder.WriteString(fmt.Sprintf("liongo_db_wait_duration_seconds %.6f\n", stats.WaitDuration.Seconds()))
	return builder.String()
}

// OutboxPrometheus 返回 Prometheus 文本格式指标
func OutboxPrometheus(ctx context.Context, db core.Db, table, deadTable string) (string, error) {
	metrics, err := Metrics(ctx, db, table, deadTable)
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	builder.WriteString("# HELP liongo_outbox_pending Unpublished outbox events\n")
	builder.WriteString("# TYPE liongo_outbox_pending gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_outbox_pending %d\n", metrics.Pending))

	builder.WriteString("# HELP liongo_outbox_locked Outbox events currently leased\n")
	builder.WriteString("# TYPE liongo_outbox_locked gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_outbox_locked %d\n", metrics.Locked))

	builder.WriteString("# HELP liongo_outbox_dead Dead letter events\n")
	builder.WriteString("# TYPE liongo_outbox_dead gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_outbox_dead %d\n", metrics.Dead))

	builder.WriteString("# HELP liongo_outbox_oldest_age_seconds Age of oldest unpublished event\n")
	builder.WriteString("# TYPE liongo_outbox_oldest_age_seconds gauge\n")
	builder.WriteString(fmt.Sprintf("liongo_outbox_oldest_age_seconds %d\n", metrics.OldestAgeSec))
	return builder.String(), nil
}

// ReplayDead 把死信重新放回 outbox, 重置 attempts/last_error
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
