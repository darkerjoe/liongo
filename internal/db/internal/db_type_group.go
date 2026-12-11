// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: TypeGroup 数据库类型分类器
// +----------------------------------------------------------------------

package internal

import "strings"

// TypeGroup 定义类型分组
type TypeGroup int

const (
	GroupNumeric  TypeGroup = iota // 数值类型（整数 + 小数）
	GroupIntegral                  // 整数类型
	GroupString                    // 字符串类型
	GroupDateTime                  // 日期时间类型
	GroupBinary                    // 二进制类型
	GroupSpatial                   // 空间类型
	GroupJSON                      // JSON 类型
	GroupOther                     // 其他类型
)

// MySQL 类型分组映射表
var typeGroups = map[string]TypeGroup{
	// 1. 整数类型（支持自增/自减）
	// MySQL
	"tinyint":   GroupIntegral,
	"smallint":  GroupIntegral,
	"mediumint": GroupIntegral,
	"int":       GroupIntegral,
	"integer":   GroupIntegral,
	"bigint":    GroupIntegral,
	// PostgreSQL
	"int2":      GroupIntegral,
	"int4":      GroupIntegral,
	"int8":      GroupIntegral,
	"serial":    GroupIntegral,
	"bigserial": GroupIntegral,

	// 2. 浮点/定点数类型（支持数值计算）
	// MySQL
	"float":   GroupNumeric,
	"double":  GroupNumeric,
	"real":    GroupNumeric,
	"decimal": GroupNumeric,
	"numeric": GroupNumeric, // MySQL/Postgre
	// PostgreSQL
	"float4": GroupNumeric,
	"float8": GroupNumeric,

	// 3. 字符串类型
	"char":       GroupString,
	"varchar":    GroupString, // MySQL/Postgre
	"tinytext":   GroupString,
	"text":       GroupString, // MySQL/Postgre
	"mediumtext": GroupString,
	"longtext":   GroupString,
	"enum":       GroupString,
	"set":        GroupString,

	// 4. 日期时间类型
	// MySQL
	"date":      GroupDateTime,
	"time":      GroupDateTime,
	"datetime":  GroupDateTime,
	"timestamp": GroupDateTime, // MySQL/Postgre
	"year":      GroupDateTime,
	// Postgre
	"timestamptz": GroupDateTime,

	// 5. 二进制类型
	"binary":     GroupBinary,
	"varbinary":  GroupBinary,
	"tinyblob":   GroupBinary,
	"blob":       GroupBinary,
	"mediumblob": GroupBinary,
	"longblob":   GroupBinary,

	// 6. 其他特殊类型
	"json":       GroupJSON,
	"geometry":   GroupSpatial,
	"point":      GroupSpatial,
	"linestring": GroupSpatial,
	"polygon":    GroupSpatial,
	"bit":        GroupOther,
	// Postgre
	"uuid": GroupOther,
}

// GetTypeGroup 获取字段类型分组
func GetTypeGroup(dataType string) TypeGroup {
	if group, ok := typeGroups[strings.ToLower(dataType)]; ok {
		return group
	}
	return GroupOther
}

// IsIntegral 判断是否整数类型
// 该类型支持 自增/自减 操作
func IsIntegral(dataType string) bool {
	return GetTypeGroup(dataType) == GroupIntegral
}

// IsString 判断是否字符串类型
func IsString(dataType string) bool {
	return GetTypeGroup(dataType) == GroupString
}

// IsNumeric 判断是否数值类型（包含整数和小数）
func IsNumeric(dataType string) bool {
	g := GetTypeGroup(dataType)
	return g == GroupIntegral || g == GroupNumeric
}
