// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 数据库迁移(版本表 + Up/Down + 校验和)
// +----------------------------------------------------------------------

package migrate

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
)

var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Migration 单个迁移
type Migration struct {
	ID   string // 版本号, 排序依据
	Name string
	Up   string
	Down string
}

// Status 迁移状态
type Status struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Applied    bool      `json:"applied"`
	AppliedAt  time.Time `json:"applied_at"`
	ChecksumOK bool      `json:"checksum_ok"`
}

type appliedRecord struct {
	name      string
	checksum  string
	appliedAt time.Time
}

// Options 迁移器配置
type Options struct {
	Table       string
	LockName    string
	LockTimeout time.Duration
	DisableLock bool
}

// Runner 迁移执行器
type Runner struct {
	db          *sql.DB
	table       string
	migrations  []Migration
	lockName    string
	lockTimeout time.Duration
	disableLock bool
	dialect     string
}

// New 创建迁移执行器; table 为空时使用 schema_migrations
func New(db core.Db, table string) (*Runner, error) {
	return NewWithOptions(db, Options{Table: table})
}

// NewWithOptions 创建迁移执行器
// 默认使用 MySQL GET_LOCK 串行化 Up/Down, 锁名 liongo_migrate_<table>
func NewWithOptions(db core.Db, opts Options) (*Runner, error) {
	if db == nil || db.DB() == nil {
		return nil, fmt.Errorf("migrate: db is nil")
	}
	table := opts.Table
	if table == "" {
		table = "schema_migrations"
	}
	if !namePattern.MatchString(table) {
		return nil, fmt.Errorf("migrate: invalid table name %q", table)
	}
	lockName := opts.LockName
	if lockName == "" {
		lockName = "liongo_migrate_" + table
	}
	if len(lockName) > 64 {
		lockName = "liongo_migrate_" + checksum(lockName)[:32]
	}
	timeout := opts.LockTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	dialect := "mysql"
	if namer, ok := db.(core.DialectNamer); ok {
		dialect = namer.DialectName()
	}
	return &Runner{
		db:          db.DB(),
		table:       table,
		lockName:    lockName,
		lockTimeout: timeout,
		disableLock: opts.DisableLock,
		dialect:     dialect,
	}, nil
}

// Add 追加一个迁移; ID 必须唯一
func (r *Runner) Add(m Migration) error {
	if m.ID == "" || !namePattern.MatchString(m.ID) {
		return fmt.Errorf("migrate: invalid migration id %q", m.ID)
	}
	if strings.TrimSpace(m.Up) == "" {
		return fmt.Errorf("migrate: migration %s has empty Up", m.ID)
	}
	for _, existing := range r.migrations {
		if existing.ID == m.ID {
			return fmt.Errorf("migrate: duplicate migration id %s", m.ID)
		}
	}
	r.migrations = append(r.migrations, m)
	return nil
}

// AddFS 从文件系统加载迁移
// 文件名格式: <id>_<name>.up.sql / <id>_<name>.down.sql
func (r *Runner) AddFS(fsys fs.FS, dir string) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return err
	}
	items := make(map[string]*Migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		base := strings.TrimSuffix(name, ".sql")
		direction := ""
		switch {
		case strings.HasSuffix(base, ".up"):
			direction = "up"
			base = strings.TrimSuffix(base, ".up")
		case strings.HasSuffix(base, ".down"):
			direction = "down"
			base = strings.TrimSuffix(base, ".down")
		default:
			continue
		}
		id, label, ok := strings.Cut(base, "_")
		if !ok {
			return fmt.Errorf("migrate: invalid migration filename %q", name)
		}
		item, exists := items[id]
		if !exists {
			item = &Migration{ID: id, Name: label}
			items[id] = item
		}
		content, err := fs.ReadFile(fsys, path.Join(dir, name))
		if err != nil {
			return err
		}
		if direction == "up" {
			item.Up = string(content)
		} else {
			item.Down = string(content)
		}
	}

	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := r.Add(*items[id]); err != nil {
			return err
		}
	}
	return nil
}

// Up 应用所有未执行的迁移
func (r *Runner) Up(ctx context.Context) ([]string, error) {
	release, err := r.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	if err := r.ensureTable(ctx); err != nil {
		return nil, err
	}
	applied, err := r.loadApplied(ctx)
	if err != nil {
		return nil, err
	}

	appliedIDs := make([]string, 0)
	for _, migration := range r.sorted() {
		if record, ok := applied[migration.ID]; ok {
			if record.checksum != checksum(migration.Up) {
				return appliedIDs, fmt.Errorf("migrate: checksum mismatch for applied migration %s", migration.ID)
			}
			continue
		}
		if err := r.exec(ctx, migration.Up); err != nil {
			return appliedIDs, fmt.Errorf("migrate: apply %s: %w", migration.ID, err)
		}
		if err := r.record(ctx, migration); err != nil {
			return appliedIDs, err
		}
		appliedIDs = append(appliedIDs, migration.ID)
	}
	return appliedIDs, nil
}

// Down 回滚最近 steps 个迁移; steps <= 0 时回滚 1 个
func (r *Runner) Down(ctx context.Context, steps int) ([]string, error) {
	if steps <= 0 {
		steps = 1
	}
	release, err := r.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	if err := r.ensureTable(ctx); err != nil {
		return nil, err
	}
	applied, err := r.loadApplied(ctx)
	if err != nil {
		return nil, err
	}

	reverted := make([]string, 0, steps)
	sorted := r.sorted()
	for i := len(sorted) - 1; i >= 0 && len(reverted) < steps; i-- {
		migration := sorted[i]
		if _, ok := applied[migration.ID]; !ok {
			continue
		}
		if strings.TrimSpace(migration.Down) == "" {
			return reverted, fmt.Errorf("migrate: migration %s has no Down", migration.ID)
		}
		if err := r.exec(ctx, migration.Down); err != nil {
			return reverted, fmt.Errorf("migrate: rollback %s: %w", migration.ID, err)
		}
		if err := r.remove(ctx, migration.ID); err != nil {
			return reverted, err
		}
		reverted = append(reverted, migration.ID)
	}
	return reverted, nil
}

// Status 返回每个迁移的应用状态
func (r *Runner) Status(ctx context.Context) ([]Status, error) {
	if err := r.ensureTable(ctx); err != nil {
		return nil, err
	}
	applied, err := r.loadApplied(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]Status, 0, len(r.migrations))
	for _, migration := range r.sorted() {
		item := Status{ID: migration.ID, Name: migration.Name}
		if record, ok := applied[migration.ID]; ok {
			item.Applied = true
			item.AppliedAt = record.appliedAt
			item.ChecksumOK = record.checksum == checksum(migration.Up)
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *Runner) sorted() []Migration {
	list := append([]Migration(nil), r.migrations...)
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

// acquire 获取 MySQL 咨询锁, 串行化多实例迁移
func (r *Runner) acquire(ctx context.Context) (func(), error) {
	if r.disableLock {
		return func() {}, nil
	}
	if r.dialect == "postgres" {
		return r.acquirePostgres(ctx)
	}
	if r.dialect == "sqlite" {
		// SQLite 使用文件级写锁；多进程迁移由调用方串行化。
		return func() {}, nil
	}
	if r.dialect == "sqlserver" {
		return r.acquireSQLServer(ctx)
	}
	seconds := int(r.lockTimeout / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	var got sql.NullInt64
	query := "SELECT GET_LOCK(?, ?)"
	if err := r.db.QueryRowContext(contextOrBackground(ctx), query, r.lockName, seconds).Scan(&got); err != nil {
		return nil, fmt.Errorf("migrate: acquire lock: %w", err)
	}
	if !got.Valid || got.Int64 != 1 {
		return nil, fmt.Errorf("migrate: acquire lock %q timed out after %s", r.lockName, r.lockTimeout)
	}
	return func() {
		_, _ = r.db.ExecContext(context.Background(), "SELECT RELEASE_LOCK(?)", r.lockName)
	}, nil
}

func (r *Runner) acquirePostgres(ctx context.Context) (func(), error) {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(r.lockName))
	key := int64(hash.Sum32())
	deadline := time.Now().Add(r.lockTimeout)
	for {
		var got bool
		err := r.db.QueryRowContext(contextOrBackground(ctx),
			"SELECT pg_try_advisory_lock($1)", key).Scan(&got)
		if err != nil {
			return nil, fmt.Errorf("migrate: acquire lock: %w", err)
		}
		if got {
			return func() {
				_, _ = r.db.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", key)
			}, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("migrate: acquire lock %q timed out after %s", r.lockName, r.lockTimeout)
		}
		select {
		case <-contextOrBackground(ctx).Done():
			return nil, contextOrBackground(ctx).Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (r *Runner) acquireSQLServer(ctx context.Context) (func(), error) {
	timeout := int(r.lockTimeout / time.Millisecond)
	if timeout < 1 {
		timeout = 1
	}
	var result int
	query := `DECLARE @result INT;
		EXEC @result = sp_getapplock @Resource=@p1, @LockMode='Exclusive', @LockOwner='Session', @LockTimeout=@p2;
		SELECT @result`
	if err := r.db.QueryRowContext(contextOrBackground(ctx), query, r.lockName, timeout).Scan(&result); err != nil {
		return nil, fmt.Errorf("migrate: acquire lock: %w", err)
	}
	if result < 0 {
		return nil, fmt.Errorf("migrate: acquire lock %q timed out after %s", r.lockName, r.lockTimeout)
	}
	return func() {
		_, _ = r.db.ExecContext(context.Background(),
			`EXEC sp_releaseapplock @Resource=@p1, @LockOwner='Session'`, r.lockName)
	}, nil
}

func (r *Runner) ensureTable(ctx context.Context) error {
	query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		version VARCHAR(128) NOT NULL,
		name VARCHAR(255) NOT NULL DEFAULT '',
		checksum VARCHAR(64) NOT NULL,
		applied_at DATETIME NOT NULL,
		PRIMARY KEY (version)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, r.table)
	if r.dialect == "postgres" {
		query = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			version VARCHAR(128) NOT NULL PRIMARY KEY,
			name VARCHAR(255) NOT NULL DEFAULT '',
			checksum VARCHAR(64) NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL
		)`, r.table)
	}
	if r.dialect == "sqlite" {
		query = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			version TEXT NOT NULL PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			checksum TEXT NOT NULL,
			applied_at DATETIME NOT NULL
		)`, r.table)
	}
	if r.dialect == "sqlserver" {
		query = fmt.Sprintf(`IF OBJECT_ID('%s','U') IS NULL CREATE TABLE %s (
			version VARCHAR(128) NOT NULL PRIMARY KEY,
			name VARCHAR(255) NOT NULL DEFAULT '',
			checksum VARCHAR(64) NOT NULL,
			applied_at DATETIME2 NOT NULL
		)`, r.table, r.table)
	}
	_, err := r.db.ExecContext(contextOrBackground(ctx), query)
	return err
}

func (r *Runner) loadApplied(ctx context.Context) (map[string]appliedRecord, error) {
	query := "SELECT version, name, checksum, applied_at FROM " + r.table
	rows, err := r.db.QueryContext(contextOrBackground(ctx), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]appliedRecord)
	for rows.Next() {
		var id string
		var record appliedRecord
		if err := rows.Scan(&id, &record.name, &record.checksum, &record.appliedAt); err != nil {
			return nil, err
		}
		applied[id] = record
	}
	return applied, rows.Err()
}

func (r *Runner) bind(query string) string {
	if r.dialect == "postgres" {
		rebound, err := dbkit.Rebind(query, dbkit.PostgresDialect{})
		if err == nil {
			return rebound
		}
	}
	if r.dialect == "sqlserver" {
		rebound, err := dbkit.Rebind(query, dbkit.SQLServerDialect{})
		if err == nil {
			return rebound
		}
	}
	return query
}

func (r *Runner) record(ctx context.Context, migration Migration) error {
	query := r.bind(fmt.Sprintf("INSERT INTO %s (version, name, checksum, applied_at) VALUES (?, ?, ?, ?)", r.table))
	_, err := r.db.ExecContext(contextOrBackground(ctx), query,
		migration.ID, migration.Name, checksum(migration.Up), time.Now())
	return err
}

func (r *Runner) remove(ctx context.Context, id string) error {
	query := r.bind("DELETE FROM " + r.table + " WHERE version = ?")
	_, err := r.db.ExecContext(contextOrBackground(ctx), query, id)
	return err
}

func (r *Runner) exec(ctx context.Context, script string) error {
	for _, statement := range splitStatements(script) {
		if _, err := r.db.ExecContext(contextOrBackground(ctx), statement); err != nil {
			return err
		}
	}
	return nil
}

func dollarTagAt(runes []rune, start int) (string, int) {
	if start >= len(runes) || runes[start] != '$' {
		return "", 0
	}
	i := start + 1
	if i < len(runes) && runes[i] == '$' {
		return "$$", 2
	}
	if i >= len(runes) {
		return "", 0
	}
	first := runes[i]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_') {
		return "", 0
	}
	for i < len(runes) {
		ch := runes[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '_' {
			i++
			continue
		}
		break
	}
	if i < len(runes) && runes[i] == '$' {
		return string(runes[start : i+1]), i + 1 - start
	}
	return "", 0
}

func checksum(sql string) string {
	sum := sha256.Sum256([]byte(sql))
	return hex.EncodeToString(sum[:])
}

func contextOrBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

// splitStatements 按分号拆分 SQL, 跳过引号/反引号/注释中的分号
func splitStatements(script string) []string {
	var statements []string
	var builder strings.Builder
	runes := []rune(script)
	var quote rune
	dollarTag := ""
	lineComment := false
	blockComment := false

	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}

		switch {
		case dollarTag != "":
			if strings.HasPrefix(string(runes[i:]), dollarTag) {
				builder.WriteString(dollarTag)
				i += len(dollarTag) - 1
				dollarTag = ""
				continue
			}
			builder.WriteRune(ch)
			continue
		case lineComment:
			if ch == '\n' {
				lineComment = false
			}
			continue
		case blockComment:
			if ch == '*' && next == '/' {
				i++
				blockComment = false
			}
			continue
		case quote != 0:
			builder.WriteRune(ch)
			if ch == '\\' && next != 0 {
				builder.WriteRune(next)
				i++
				continue
			}
			if ch == quote {
				if next == quote {
					builder.WriteRune(next)
					i++
					continue
				}
				quote = 0
			}
			continue
		}

		switch {
		case ch == '-' && next == '-':
			lineComment = true
			continue
		case ch == '#':
			lineComment = true
			continue
		case ch == '/' && next == '*':
			blockComment = true
			continue
		case ch == '$':
			if tag, length := dollarTagAt(runes, i); tag != "" {
				dollarTag = tag
				builder.WriteString(tag)
				i += length - 1
				continue
			}
			builder.WriteRune(ch)
			continue
		case ch == '\'' || ch == '"' || ch == '`':
			quote = ch
			builder.WriteRune(ch)
			continue
		case ch == ';':
			if statement := strings.TrimSpace(builder.String()); statement != "" {
				statements = append(statements, statement)
			}
			builder.Reset()
			continue
		}
		builder.WriteRune(ch)
	}

	if statement := strings.TrimSpace(builder.String()); statement != "" {
		statements = append(statements, statement)
	}
	return statements
}
