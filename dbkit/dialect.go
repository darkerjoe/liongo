// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package dbkit defines the public SQL dialect contract for Liongo DB drivers.
// +----------------------------------------------------------------------

// Package dbkit defines the public SQL dialect contract for Liongo DB drivers.
//
// Driver modules can implement Dialect and a core.Db factory without importing
// Liongo's internal packages.
package dbkit

import (
	"fmt"
	"strings"
)

// MetadataColumn is the portable column metadata used by DB drivers.
type MetadataColumn struct {
	Name       string
	DataType   string
	Length     int
	PrimaryKey bool
	Indexed    bool
}

// TableMetadata is the portable table metadata used by DB drivers.
type TableMetadata struct {
	Name       string
	PrimaryKey string
	UID        string
	Columns    []MetadataColumn
}

// LimitPlan is the dialect-specific pagination clause.
type LimitPlan struct {
	Prepared string
	Literal  string
	Args     []any
}

// Capabilities describes optional SQL features supported by a dialect.
type Capabilities struct {
	Returning    bool
	Upsert       bool
	LimitOffset  bool
	DeleteLimit  bool
	AdvisoryLock bool
}

// Dialect is the SQL dialect contract used by Liongo DB drivers.
type Dialect interface {
	Name() string
	Placeholder(index int) string
	Quote(identifier string) string
	MetadataQuery(schema, table string) (string, []any)
	Paginate(limit, offset int, ordered, force bool) (LimitPlan, error)
	Capabilities() Capabilities
}

// MySQLDialect implements Dialect for MySQL.
type MySQLDialect struct{}

func (MySQLDialect) Name() string           { return "mysql" }
func (MySQLDialect) Placeholder(int) string { return "?" }
func (MySQLDialect) Quote(identifier string) string {
	return "`" + strings.ReplaceAll(identifier, "`", "``") + "`"
}
func (MySQLDialect) Capabilities() Capabilities {
	return Capabilities{Returning: false, Upsert: true, LimitOffset: true, DeleteLimit: true, AdvisoryLock: true}
}

func (MySQLDialect) Paginate(limit, offset int, ordered, force bool) (LimitPlan, error) {
	return standardLimit(limit, offset, force), nil
}

func (MySQLDialect) MetadataQuery(schema, table string) (string, []any) {
	const query = `
SELECT
    cols.COLUMN_NAME,
    cols.DATA_TYPE,
    CASE WHEN pk.COLUMN_NAME IS NOT NULL THEN 1 ELSE 0 END AS IsPk,
    CASE WHEN idx.COLUMN_NAME IS NOT NULL THEN 1 ELSE 0 END AS IsId,
    COALESCE(cols.CHARACTER_MAXIMUM_LENGTH, cols.NUMERIC_PRECISION, cols.DATETIME_PRECISION, 0) AS COLUMN_LENGTH
FROM INFORMATION_SCHEMA.COLUMNS cols
LEFT JOIN (
    SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
    WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND CONSTRAINT_NAME = 'PRIMARY'
) pk ON cols.COLUMN_NAME = pk.COLUMN_NAME
LEFT JOIN (
    SELECT DISTINCT COLUMN_NAME FROM INFORMATION_SCHEMA.STATISTICS
    WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND INDEX_NAME != 'PRIMARY'
) idx ON cols.COLUMN_NAME = idx.COLUMN_NAME
WHERE cols.TABLE_SCHEMA = ? AND cols.TABLE_NAME = ?
ORDER BY cols.ORDINAL_POSITION`
	return query, []any{schema, table, schema, table, schema, table}
}

// PostgresDialect implements Dialect for PostgreSQL.
type PostgresDialect struct{}

func (PostgresDialect) Name() string { return "postgres" }
func (PostgresDialect) Placeholder(index int) string {
	return fmt.Sprintf("$%d", index)
}
func (PostgresDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
func (PostgresDialect) Capabilities() Capabilities {
	return Capabilities{Returning: true, Upsert: true, LimitOffset: true, DeleteLimit: false, AdvisoryLock: true}
}

func (PostgresDialect) Paginate(limit, offset int, ordered, force bool) (LimitPlan, error) {
	return standardLimit(limit, offset, force), nil
}

func (PostgresDialect) MetadataQuery(schema, table string) (string, []any) {
	const query = `
SELECT
    c.column_name,
    c.data_type,
    CASE WHEN pk.column_name IS NOT NULL THEN 1 ELSE 0 END AS is_pk,
    CASE WHEN idx.column_name IS NOT NULL THEN 1 ELSE 0 END AS is_id,
    COALESCE(c.character_maximum_length, c.numeric_precision, c.datetime_precision, 0) AS column_length
FROM information_schema.columns c
LEFT JOIN (
    SELECT kcu.column_name
    FROM information_schema.table_constraints tc
    JOIN information_schema.key_column_usage kcu
      ON kcu.constraint_name = tc.constraint_name
     AND kcu.table_schema = tc.table_schema
     AND kcu.table_name = tc.table_name
    WHERE tc.constraint_type = 'PRIMARY KEY'
      AND tc.table_schema = $1 AND tc.table_name = $2
) pk ON c.column_name = pk.column_name
LEFT JOIN (
    SELECT DISTINCT a.attname AS column_name
    FROM pg_index i
    JOIN pg_class t ON t.oid = i.indrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = ANY(i.indkey)
    WHERE n.nspname = $1 AND t.relname = $2 AND NOT i.indisprimary
) idx ON c.column_name = idx.column_name
WHERE c.table_schema = $1 AND c.table_name = $2
ORDER BY c.ordinal_position`
	return query, []any{schema, table}
}

// SQLiteDialect implements Dialect for SQLite.
type SQLiteDialect struct{}

func (SQLiteDialect) Name() string           { return "sqlite" }
func (SQLiteDialect) Placeholder(int) string { return "?" }
func (SQLiteDialect) Quote(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
func (SQLiteDialect) Capabilities() Capabilities {
	return Capabilities{Returning: true, Upsert: true, LimitOffset: true, DeleteLimit: false, AdvisoryLock: false}
}

func (SQLiteDialect) Paginate(limit, offset int, ordered, force bool) (LimitPlan, error) {
	return standardLimit(limit, offset, force), nil
}

func (SQLiteDialect) MetadataQuery(schema, table string) (string, []any) {
	const query = `
SELECT
    m.name,
    m.type,
    CASE WHEN m.pk > 0 THEN 1 ELSE 0 END AS is_pk,
    CASE WHEN EXISTS (
        SELECT 1
        FROM pragma_index_list(?) il
        JOIN pragma_index_info(il.name) ii
        WHERE ii.name = m.name
    ) THEN 1 ELSE 0 END AS is_id,
    0 AS column_length
FROM pragma_table_info(?) m
ORDER BY m.cid`
	return query, []any{table, table}
}

// SQLServerDialect implements Dialect for Microsoft SQL Server.
type SQLServerDialect struct{}

func (SQLServerDialect) Name() string { return "sqlserver" }
func (SQLServerDialect) Placeholder(index int) string {
	return fmt.Sprintf("@p%d", index)
}
func (SQLServerDialect) Quote(identifier string) string {
	return "[" + strings.ReplaceAll(identifier, "]", "]]") + "]"
}
func (SQLServerDialect) Capabilities() Capabilities {
	return Capabilities{Returning: true, Upsert: true, LimitOffset: true, DeleteLimit: false, AdvisoryLock: true}
}

func (SQLServerDialect) Paginate(limit, offset int, ordered, force bool) (LimitPlan, error) {
	if limit <= 0 && !force {
		return LimitPlan{}, nil
	}
	if !ordered {
		return LimitPlan{}, fmt.Errorf("dbkit: sqlserver pagination requires ORDER BY")
	}
	if limit <= 0 {
		limit = 1
	}
	if offset < 0 {
		offset = 0
	}
	return LimitPlan{
		Prepared: "OFFSET ? ROWS FETCH NEXT ? ROWS ONLY",
		Literal:  fmt.Sprintf("OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, limit),
		Args:     []any{offset, limit},
	}, nil
}

func (SQLServerDialect) MetadataQuery(schema, table string) (string, []any) {
	const query = `
SELECT
    c.COLUMN_NAME,
    c.DATA_TYPE,
    CASE WHEN pk.COLUMN_NAME IS NOT NULL THEN 1 ELSE 0 END AS is_pk,
    CASE WHEN idx.column_name IS NOT NULL THEN 1 ELSE 0 END AS is_id,
    COALESCE(c.CHARACTER_MAXIMUM_LENGTH, c.NUMERIC_PRECISION, c.DATETIME_PRECISION, 0) AS column_length
FROM INFORMATION_SCHEMA.COLUMNS c
LEFT JOIN (
    SELECT kcu.COLUMN_NAME
    FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS tc
    JOIN INFORMATION_SCHEMA.KEY_COLUMN_USAGE kcu
      ON kcu.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
     AND kcu.TABLE_SCHEMA = tc.TABLE_SCHEMA
     AND kcu.TABLE_NAME = tc.TABLE_NAME
    WHERE tc.CONSTRAINT_TYPE = 'PRIMARY KEY'
      AND tc.TABLE_SCHEMA = @p1 AND tc.TABLE_NAME = @p2
) pk ON c.COLUMN_NAME = pk.COLUMN_NAME
LEFT JOIN (
    SELECT DISTINCT c2.name AS column_name
    FROM sys.indexes i
    JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
    JOIN sys.columns c2 ON c2.object_id = ic.object_id AND c2.column_id = ic.column_id
    JOIN sys.tables t ON t.object_id = i.object_id
    JOIN sys.schemas s ON s.schema_id = t.schema_id
    WHERE s.name = @p1 AND t.name = @p2 AND i.is_primary_key = 0
) idx ON c.COLUMN_NAME = idx.column_name
WHERE c.TABLE_SCHEMA = @p1 AND c.TABLE_NAME = @p2
ORDER BY c.ORDINAL_POSITION`
	return query, []any{schema, table}
}

func standardLimit(limit, offset int, force bool) LimitPlan {
	if limit > 0 {
		if offset > 0 {
			return LimitPlan{
				Prepared: "LIMIT ? OFFSET ?",
				Literal:  fmt.Sprintf("LIMIT %d OFFSET %d", limit, offset),
				Args:     []any{limit, offset},
			}
		}
		return LimitPlan{
			Prepared: "LIMIT ?",
			Literal:  fmt.Sprintf("LIMIT %d", limit),
			Args:     []any{limit},
		}
	}
	if force {
		return LimitPlan{Prepared: "LIMIT 1", Literal: "LIMIT 1"}
	}
	return LimitPlan{}
}

// Rebind converts '?' placeholders to dialect placeholders.
// It skips quoted strings and quoted identifiers.
func Rebind(query string, dialect Dialect) (string, error) {
	if dialect == nil {
		return "", fmt.Errorf("dbkit: nil dialect")
	}
	if dialect.Name() == "mysql" || dialect.Name() == "sqlite" {
		return query, nil
	}
	var builder strings.Builder
	builder.Grow(len(query) + 16)
	index := 0
	var quote rune
	for _, char := range query {
		if quote != 0 {
			builder.WriteRune(char)
			if char == quote {
				quote = 0
			}
			continue
		}
		switch char {
		case '\'', '"', '`':
			quote = char
			builder.WriteRune(char)
		case '?':
			index++
			builder.WriteString(dialect.Placeholder(index))
		default:
			builder.WriteRune(char)
		}
	}
	if quote != 0 {
		return "", fmt.Errorf("dbkit: unterminated quoted string")
	}
	return builder.String(), nil
}
