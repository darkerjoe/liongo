// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: TableInformation 数据库表信息
// +----------------------------------------------------------------------

package internal

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/dbkit"
)

// 库表字段信息结构体
type TableColumns struct {
	Name string `json:"name"`  // 字段名称
	Type string `json:"type"`  // 字段类型
	Leng int    `json:"leng"`  // 字段长度
	IsPk bool   `json:"is_pk"` // 是否主键
	IsId bool   `json:"is_id"` // 是否索引字段
}

// 库表信息结构体
type TableInfo struct {
	Name    string `json:"table_name"` // 表名
	Pid     string `json:"pid"`        // 表主键名
	Uid     string `json:"uid"`        // 表外键名
	Columns []TableColumns
}

// Initialize 初始化, 执行 SQL 取得结构体需要的信息
func (ti *TableInfo) Initialize(db *sql.DB, schema, tableName string, dialect dbkit.Dialect) (*TableInfo, error) {
	if dialect == nil {
		return nil, fmt.Errorf("db: metadata dialect is nil")
	}
	query, args := dialect.MetadataQuery(schema, tableName)
	if query == "" {
		return nil, fmt.Errorf("db: metadata query is not implemented for %s", dialect.Name())
	}
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 解析执行结果到结构体
	ti.Name = tableName
	ti.Pid = ""
	ti.Uid = ""
	ti.Columns = []TableColumns{}
	// 主键切片, 防止多个主键
	var pks []string
	// 循环赋值
	for rows.Next() {
		var col TableColumns
		var isPk, isId int
		err := rows.Scan(&col.Name, &col.Type, &isPk, &isId, &col.Leng)
		if err != nil {
			return nil, err
		}
		col.IsPk = isPk == 1
		col.IsId = isId == 1

		ti.Columns = append(ti.Columns, col)

		if col.IsPk {
			pks = append(pks, col.Name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ti.Pid = strings.Join(pks, ",")
	// 找出 uid
	for _, column := range ti.Columns {
		if column.Name == "uid" && column.IsId {
			ti.Uid = "uid"
		}
	}

	return ti, nil
}

// IsPid 检查是否主键
func (ti *TableInfo) IsPid(key string) bool {
	if strings.Contains(ti.Pid, ",") {
		for pid := range strings.SplitSeq(ti.Pid, ",") {
			if key == pid {
				return true
			}
		}
	}
	return key == ti.Pid
}

// HasUid 检查是否存在 uid 字段
func (ti *TableInfo) HasUid() bool {
	for _, item := range ti.Columns {
		if item.Name == "uid" && item.IsId {
			return true
		}
	}
	return false
}

// Column 返回表字段列表
func (ti *TableInfo) Column() string {
	var result string
	for _, column := range ti.Columns {
		result = result + column.Name + ","
	}
	return strings.TrimRight(result, ",")
}

// ColumnType 返回字段的类型
func (ti *TableInfo) ColumnType(name string) (string, bool) {
	for _, column := range ti.Columns {
		if column.Name == name {
			return column.Type, true
		}
	}
	return "", false
}

// ColumnLeng 返回字段的长度
func (ti *TableInfo) ColumnLeng(name string) (int, bool) {
	for _, column := range ti.Columns {
		if column.Name == name {
			return column.Leng, true
		}
	}
	return 0, false
}

// 组装的 SQL 语句
var query = `
SELECT 
    cols.COLUMN_NAME,
    cols.DATA_TYPE,
    CASE WHEN pk.COLUMN_NAME IS NOT NULL THEN 1 ELSE 0 END AS IsPk,
    CASE WHEN idx.COLUMN_NAME IS NOT NULL THEN 1 ELSE 0 END AS IsId,
    COALESCE(cols.CHARACTER_MAXIMUM_LENGTH, 
             cols.NUMERIC_PRECISION, 
             cols.DATETIME_PRECISION, 
             0) AS COLUMN_LENGTH
FROM INFORMATION_SCHEMA.COLUMNS cols
LEFT JOIN (
    SELECT COLUMN_NAME 
    FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE 
    WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND CONSTRAINT_NAME = 'PRIMARY'
) pk ON cols.COLUMN_NAME = pk.COLUMN_NAME
LEFT JOIN (
    SELECT DISTINCT COLUMN_NAME 
    FROM INFORMATION_SCHEMA.STATISTICS 
    WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND INDEX_NAME != 'PRIMARY'
) idx ON cols.COLUMN_NAME = idx.COLUMN_NAME
WHERE cols.TABLE_SCHEMA = ? AND cols.TABLE_NAME = ?
ORDER BY cols.ORDINAL_POSITION`
