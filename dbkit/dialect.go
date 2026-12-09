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

func (PostgresDialect) MetadataQuery(schema, table string) (string, []any) {
	// Full pg_catalog/index query lands in Phase 2.
	return "", nil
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

func (SQLiteDialect) MetadataQuery(schema, table string) (string, []any) {
	// PRAGMA-based metadata lands in Phase 3.
	return "", nil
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
	return Capabilities{Returning: false, Upsert: true, LimitOffset: true, DeleteLimit: false, AdvisoryLock: true}
}

func (SQLServerDialect) MetadataQuery(schema, table string) (string, []any) {
	// sys/information_schema metadata query lands in Phase 4.
	return "", nil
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
