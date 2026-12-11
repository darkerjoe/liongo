// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MysqlBuilder Mysql驱动构建器
// +----------------------------------------------------------------------

package builder

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/internal/db/condition"
	"github.com/darkerjoe/liongo/internal/db/internal"
)

type MysqlBuilder struct {
	IsRender  bool               // 渲染状态, 防止重复渲染
	TyRender  string             // 渲染类型, find/select/insert...
	Recorder  internal.Recorder  // SQL语句记录器
	TableInfo internal.TableInfo // 真实的表名, 包含前缀的
	limit     int                // LIMIT 条数, <=0 表示不限制
	offset    int
	dialect   dbkit.Dialect // OFFSET 偏移
}

// 架构函数
func NewMysqlBuilder(tableInfo internal.TableInfo) core.DbBuilder {
	return NewBuilder(tableInfo, dbkit.MySQLDialect{})
}

// NewBuilder 使用指定方言创建 SQL 构建器；为零值时默认 MySQL。
func NewBuilder(tableInfo internal.TableInfo, dialect dbkit.Dialect) core.DbBuilder {
	if dialect == nil {
		dialect = dbkit.MySQLDialect{}
	}
	ins := &MysqlBuilder{
		IsRender: false, TyRender: "", TableInfo: tableInfo, dialect: dialect,
	}

	// 初始化查询字段
	ins.Recorder.Field = tableInfo.Column()

	return ins
}

// Field 查询字段
func (b *MysqlBuilder) Field(field string) core.DbBuilder {
	if field == "" {
		return b
	}
	var comFields []string
	var lawFields []string
	if strings.Contains(field, ",") {
		comFields = strings.Split(field, ",")
	} else {
		comFields = []string{field}
	}
	for _, column := range b.TableInfo.Columns {
		for _, com := range comFields {
			if com == column.Name {
				lawFields = append(lawFields, com)
			}
		}
	}
	if len(lawFields) == 0 {
		return b
	}
	b.Recorder.Field = strings.Join(lawFields, ",")
	return b
}

// Where 相等条件
func (b *MysqlBuilder) Where(where map[string]any) core.DbBuilder {
	// 过滤非法字段以及保证顺序一致
	for _, column := range b.TableInfo.Columns {
		if val, ok := where[column.Name]; ok {
			// 同一列的等值条件只写一次, 避免重复调用 Where 造成条件膨胀
			if b.hasWhere(column.Name) {
				continue
			}
			b.Recorder.Where.Condis = append(b.Recorder.Where.Condis, column.Name+" = ?")
			b.Recorder.Where.Params = append(b.Recorder.Where.Params, val)
			b.Recorder.Where.Statem = append(b.Recorder.Where.Statem, column.Name+fmt.Sprintf(" = %v", val))
		}
	}
	return b
}

// hasColumn 判断列是否属于当前表
func (b *MysqlBuilder) hasColumn(columnName string) bool {
	for _, column := range b.TableInfo.Columns {
		if column.Name == columnName {
			return true
		}
	}
	return false
}

// hasWhere 判断某列是否已有等值条件
func (b *MysqlBuilder) hasWhere(columnName string) bool {
	prefix := columnName + " = ?"
	for _, condi := range b.Recorder.Where.Condis {
		if condi == prefix {
			return true
		}
	}
	return false
}

// Limit 限制返回条数
func (b *MysqlBuilder) Limit(limit int) core.DbBuilder {
	if limit < 0 {
		limit = 0
	}
	b.limit = limit
	return b
}

// Offset 跳过前 N 条
func (b *MysqlBuilder) Offset(offset int) core.DbBuilder {
	if offset < 0 {
		offset = 0
	}
	b.offset = offset
	return b
}

// ConditionWhere 扩展条件
// ConditionWhere 扩展条件
func (b *MysqlBuilder) ConditionWhere(conditions []core.DbCondition) core.DbBuilder {
	for _, condition := range conditions {
		// 条件对象的列名同样必须通过白名单, 否则等同于拼接注入
		if namer, ok := condition.(interface{ ColumnName() string }); ok {
			if !b.hasColumn(namer.ColumnName()) {
				b.Recorder.Error = append(
					b.Recorder.Error,
					fmt.Errorf("invalid condition column %q", namer.ColumnName()),
				)
				continue
			}
		}
		condis, params := condition.BuildPreSql()
		b.Recorder.Where.Condis = append(b.Recorder.Where.Condis, condis...)
		b.Recorder.Where.Params = append(b.Recorder.Where.Params, params...)
		b.Recorder.Where.Statem = append(b.Recorder.Where.Statem, condition.BuildStrSql())
	}
	return b
}

// Data 更新数据
// 此方法收集的数据仅用于 Update 操作!
func (b *MysqlBuilder) Data(data map[string]any) core.DbBuilder {
	// Data 数据不能重复写入
	if len(b.Recorder.Data.Condis) != 0 {
		return b
	}
	// 过滤非法字段以及保证顺序一致
	for _, column := range b.TableInfo.Columns {
		if val, ok := data[column.Name]; ok {
			// 存在主键则加入 Where 数据
			if b.TableInfo.IsPid(column.Name) {
				b.Where(map[string]any{column.Name: val})
				continue
			}
			b.Recorder.Data.Condis = append(b.Recorder.Data.Condis, column.Name+" = ?")
			b.Recorder.Data.Params = append(b.Recorder.Data.Params, val)
			b.Recorder.Data.Statem = append(b.Recorder.Data.Statem, column.Name+fmt.Sprintf(" = %v", val))
		}
	}
	return b
}

// Order 查询排序
// optimize 表示自动优化排序, 为 true 时, 将限定 数值/整数 类型
// 一些建议:
//  1. 能用数值/整数排，就不用字符串排（性能差异巨大）
//  2. 禁止直接对 TEXT/BLOB/JSON 排序，如有需求，请提取其中的短字段或转为 VARCHAR
//  3. 显式处理 NULL：如果你在意 NULL 的位置，用 NULLS FIRST/LAST 显式声明
func (b *MysqlBuilder) Order(order map[string]string, optimize bool) core.DbBuilder {
	// 排序字段白名单
	allowFields := make(map[string]bool)
	// 排序方向白名单
	allowOrder := []string{"ASC", "DESC"}
	// 合法的排序数据
	lawOrder := make(map[string]string)

	// 构建排序字段白名单
	for _, column := range b.TableInfo.Columns {
		if optimize {
			if internal.IsIntegral(column.Type) || internal.IsNumeric(column.Type) {
				allowFields[column.Name] = true
			}
		} else {
			allowFields[column.Name] = true
		}
	}
	// 构建合法排序数据
	for key, val := range order {
		if allowFields[key] {
			val = strings.ToUpper(val)
			for _, sort := range allowOrder {
				if val == sort {
					lawOrder[key] = sort
				}
			}
		}
	}
	var keyAndVal []string
	if len(lawOrder) != 0 {
		if optimize {
			// 保证排序字段顺序
			// 当有两个以上排序字段时, 顺序不同, 返回结果也将不同
			// 因此, 在优化模式下将按照表字段排列
			for _, column := range b.TableInfo.Columns {
				if val, ok := lawOrder[column.Name]; ok {
					keyAndVal = append(keyAndVal, fmt.Sprintf("%s %s", column.Name, val))
				}
			}
		} else {
			for key, val := range lawOrder {
				keyAndVal = append(keyAndVal, fmt.Sprintf("%s %s", key, val))
			}
		}
		b.Recorder.Order = "ORDER BY " + strings.Join(keyAndVal, ", ")
	}
	return b
}

// Find 单条查找
// SELECT 指定字段 FROM 表名 WHERE 条件 ORDER BY 字段名 ASC|DESC LIMIT 1;
func (b *MysqlBuilder) Find() core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		b.Recorder.ClearConst() // 清空 Recorder.Const 数据
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "SELECT")
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "SELECT")
	// 2. 加入指定字段
	b.parseField()
	// 3. 加入 FROM 头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "FROM "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "FROM "+b.TableInfo.Name)
	// 4. 查询条件 + 排序条件
	b.parseWhere().parseOrder()
	// 5. 结果限定: 无显式 limit 时 Find 固定 LIMIT 1
	b.appendLimit(true)

	b.IsRender = true
	b.TyRender = "Find"

	return b
}

// Select 多条查找
// SELECT 指定字段 FROM 表名 WHERE 条件 ORDER BY 字段名 ASC|DESC;
func (b *MysqlBuilder) Select() core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		// 清空 Recorder.Const 数据
		b.Recorder.ClearConst()
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "SELECT")
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "SELECT")
	// 2. 加入指定字段
	b.parseField()
	// 3. 加入 FROM 头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "FROM "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "FROM "+b.TableInfo.Name)
	// 4. 查询条件 + 排序条件
	b.parseWhere().parseOrder()
	// 5. 结果限定(Select 仅在显式 Limit 时追加)
	b.appendLimit(false)

	b.IsRender = true
	b.TyRender = "Select"

	return b
}

// Insert 新增
// INSERT INTO 表名 (字段1, 字段2) VALUES (值1, 值2);
func (b *MysqlBuilder) Insert(data map[string]any) core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		// 清空 Recorder.Const 数据
		b.Recorder.ClearConst()
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "INSERT INTO "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "INSERT INTO "+b.TableInfo.Name)

	if len(data) == 0 {
		b.Recorder.Error = append(
			b.Recorder.Error,
			fmt.Errorf("no new data insert, please check the parameter (data)"),
		)
		return b
	}
	// 循环取得新增键值
	var preKeys []string // 预查询插入字段
	var preHold []string // 预查询占位符
	var strValue []any   // 非安全插入值
	// 过滤非法字段以及保证顺序一致
	for _, column := range b.TableInfo.Columns {
		if val, ok := data[column.Name]; ok {
			preKeys = append(preKeys, column.Name)
			preHold = append(preHold, "?")
			strValue = append(strValue, val)
			b.Recorder.Const.Params = append(b.Recorder.Const.Params, val)
		}
	}
	keysToStr := strings.Join(preKeys, ", ")
	holdToStr := strings.Join(preHold, ", ")
	sql := "( " + keysToStr + " ) VALUES ( " + holdToStr + " )"
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, sql)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "( "+keysToStr+" )")
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "VALUES ( "+literalValues(strValue)+" )")

	b.IsRender = true
	b.TyRender = "Insert"

	return b
}

// Inserts 新增多条
func (b *MysqlBuilder) Inserts(data []map[string]any) core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		// 清空 Recorder.Const 数据
		b.Recorder.ClearConst()
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "INSERT INTO "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "INSERT INTO "+b.TableInfo.Name)

	if len(data) == 0 {
		b.Recorder.Error = append(
			b.Recorder.Error,
			fmt.Errorf("no new data insert, please check the parameter (data)"),
		)
		return b
	}
	// 选择一条构建 query 语句
	choiceOne := data[0]
	var preKeys []string // 预查询插入字段
	var preHold []string // 预查询占位符
	for _, column := range b.TableInfo.Columns {
		if _, ok := choiceOne[column.Name]; ok {
			preKeys = append(preKeys, column.Name)
			preHold = append(preHold, "?")
		}
	}
	preKeysToStr := strings.Join(preKeys, ", ")
	preHoldToStr := strings.Join(preHold, ", ")
	preSqlCondis := "( " + preKeysToStr + " ) VALUES ( " + preHoldToStr + " )"
	_ = preSqlCondis
	rows := make([]string, 0, len(data))
	for _, item := range data {
		for _, key := range preKeys {
			if _, ok := item[key]; !ok {
				b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("missing column %q in batch row", key))
				return b
			}
		}
		rows = append(rows, "( "+preHoldToStr+" )")
		for _, key := range preKeys {
			b.Recorder.Const.Params = append(b.Recorder.Const.Params, item[key])
		}
	}
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis,
		"( "+preKeysToStr+" ) VALUES "+strings.Join(rows, ", "))
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem,
		"( "+preKeysToStr+" )")
	for _, item := range data {
		items := make([]any, 0, len(preKeys))
		for _, key := range preKeys {
			items = append(items, item[key])
		}
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "VALUES ( "+literalValues(items)+" )")
	}

	b.IsRender = true
	b.TyRender = "Inserts"

	return b
}

// Update 更新
// UPDATE 表名 SET 字段1 = 值1, 字段2 = 值2 WHERE 条件
func (b *MysqlBuilder) Update(data map[string]any) core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		b.Recorder.ClearConst() // 清空 Recorder.Const 数据
	}
	if len(data) != 0 {
		b.Data(data)
	}
	// 数据与条件必须同时存在: 无条件 UPDATE 会更新全表
	if len(b.Recorder.Data.Condis) == 0 {
		b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("no data available for update"))
		return b
	}
	if len(b.Recorder.Where.Condis) == 0 {
		b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("lack of update conditions"))
		return b
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "UPDATE "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "UPDATE "+b.TableInfo.Name)
	// 2. 更新数据 + 更新条件
	b.parseData().parseWhere()

	b.IsRender = true
	b.TyRender = "Update"

	return b
}

// Inc 自增更新
// 最终生成的语句可能是: UPDATE `it_task` SET `score` = `score` + 1  WHERE  `id` = 1
func (b *MysqlBuilder) Inc(column string, sep int) core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		b.Recorder.ClearConst() // 清空 Recorder.Const 数据
	}
	// 检查字段是否符合操作
	columnType, exist := b.TableInfo.ColumnType(column)
	if !exist {
		b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("field(%s) does not exist", column))
		return b
	}
	if !internal.IsIntegral(columnType) {
		b.Recorder.Error = append(
			b.Recorder.Error,
			fmt.Errorf("field(%s) dose not support Inc() operation: is not integral type", column),
		)
		return b
	}
	// 检查 Where 条件
	if len(b.Recorder.Where.Condis) == 0 {
		b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("lack of update conditions"))
		return b
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "UPDATE "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "UPDATE "+b.TableInfo.Name)
	// 2. 加入更新数据
	if sep <= 0 {
		sep = 1
	}
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "SET "+column+" = "+column+" + ?")
	b.Recorder.Const.Statem = append(
		b.Recorder.Const.Statem,
		"SET "+column+" = "+column+" + "+strconv.Itoa(sep),
	)
	b.Recorder.Const.Params = append(b.Recorder.Const.Params, sep)
	// 3. 加入更新条件
	b.parseWhere()

	b.IsRender = true
	b.TyRender = "Inc"

	return b
}

// Dec 自减更新
// 最终生成的语句可能是: UPDATE `it_task` SET `score` = `score` - 1  WHERE  `id` = 1
func (b *MysqlBuilder) Dec(column string, sep int) core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		b.Recorder.ClearConst() // 清空 Recorder.Const 数据
	}
	// 检查字段是否符合操作
	columnType, exist := b.TableInfo.ColumnType(column)
	if !exist {
		b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("field(%s) does not exist", column))
		return b
	}
	if !internal.IsIntegral(columnType) {
		b.Recorder.Error = append(
			b.Recorder.Error,
			fmt.Errorf("field(%s) dose not support Dec() operation: is not integral type", column),
		)
		return b
	}
	// 检查 Where 条件
	if len(b.Recorder.Where.Condis) == 0 {
		b.Recorder.Error = append(b.Recorder.Error, fmt.Errorf("lack of update conditions"))
		return b
	}
	// 1. 加入操作声明头
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "UPDATE "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "UPDATE "+b.TableInfo.Name)
	// 2. 加入更新数据
	if sep <= 0 {
		sep = 1
	}
	quoted := b.dialect.Quote(column)
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "SET "+quoted+" = "+quoted+" - ?")
	b.Recorder.Const.Statem = append(
		b.Recorder.Const.Statem,
		"SET "+quoted+" = "+quoted+" - "+strconv.Itoa(sep),
	)
	b.Recorder.Const.Params = append(b.Recorder.Const.Params, sep)
	// 3. 加入更新条件
	b.parseWhere()

	b.IsRender = true
	b.TyRender = "Inc"

	return b
}

// Count 构建 COUNT(*) 查询
func (b *MysqlBuilder) Count() core.DbBuilder {
	if b.IsRender {
		b.Recorder.ClearConst()
	}
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "SELECT COUNT(*) FROM "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "SELECT COUNT(*) FROM "+b.TableInfo.Name)
	b.parseWhere()

	b.IsRender = true
	b.TyRender = "Count"

	return b
}

// appendLimit 追加 LIMIT/OFFSET
// force 为 true 且无显式 limit 时追加 LIMIT 1(Find 语义)
func (b *MysqlBuilder) appendLimit(force bool) {
	ordered := b.Recorder.Order != ""
	if b.dialect.Name() == "sqlserver" && force && !ordered {
		// Find 语义只需要单条记录；补一个合法但无业务排序的 ORDER BY。
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "ORDER BY (SELECT NULL)")
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "ORDER BY (SELECT NULL)")
		ordered = true
	}
	plan, err := b.dialect.Paginate(b.limit, b.offset, ordered, force)
	if err != nil {
		b.Recorder.Error = append(b.Recorder.Error, err)
		return
	}
	if plan.Prepared == "" && plan.Literal == "" {
		return
	}
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, plan.Prepared)
	b.Recorder.Const.Params = append(b.Recorder.Const.Params, plan.Args...)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, plan.Literal)
}

// Delete 删除
// DELETE FROM 表名 WHERE 条件;
func (b *MysqlBuilder) Delete(id []int) core.DbBuilder {
	// 检测是否已输出
	if b.IsRender {
		// 清空 Recorder.Const 数据
		b.Recorder.ClearConst()
	}
	// 检测是否已设置条件
	if len(b.Recorder.Where.Condis) == 0 && len(id) == 0 {
		b.Recorder.Error = append(
			b.Recorder.Error,
			fmt.Errorf("illegal operation: where condition is empty"),
		)
		return b
	}
	b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "DELETE FROM "+b.TableInfo.Name)
	b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "DELETE FROM "+b.TableInfo.Name)
	// 生成主键条件
	if len(id) != 0 {
		// 首先清空已有的 Where 条件: 防止重复
		b.Recorder.ClearWhere()
		// 单个主键值
		if len(id) == 1 {
			b.Where(map[string]any{b.TableInfo.Pid: id[0]})
		} else { // 多个主键值, IN
			var idExpireCondition condition.Expire[int]
			idExpireCondition.SetColumn(b.TableInfo.Pid)
			idExpireCondition.Expir = "in"
			idExpireCondition.Value = id
			b.ConditionWhere([]core.DbCondition{&idExpireCondition})
		}
	}
	// 解析生成 Where
	b.parseWhere()

	b.IsRender = true
	b.TyRender = "Delete"

	return b
}

// literalValues 生成非安全字面量列表(仅用于日志, 禁止执行)
func literalValues(values []any) string {
	parts := make([]string, 0, len(values))
	for _, val := range values {
		parts = append(parts, fmt.Sprintf("%v", val))
	}
	return strings.Join(parts, ", ")
}

// ---------- parse start
// parseField 生成最终 Const (Recorder.Field 到 Recorder.Const)
func (b *MysqlBuilder) parseField() *MysqlBuilder {
	if b.Recorder.Field != "" {
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, b.Recorder.Field)
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, b.Recorder.Field)
	}
	return b
}

// parseData 生成最终 Const (Recorder.Data 到 Recorder.Const)
func (b *MysqlBuilder) parseData() *MysqlBuilder {
	if len(b.Recorder.Data.Condis) != 0 {
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "SET")
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "SET")
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, strings.Join(b.Recorder.Data.Condis, ", "))
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, strings.Join(b.Recorder.Data.Statem, ", "))
		b.Recorder.Const.Params = append(b.Recorder.Const.Params, b.Recorder.Data.Params...)
	}
	return b
}

// parseWhere 生成最终 Const (Recorder.Where 到 Recorder.Const)
func (b *MysqlBuilder) parseWhere() *MysqlBuilder {
	if len(b.Recorder.Where.Condis) != 0 {
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, "WHERE")
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, "WHERE")
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, strings.Join(b.Recorder.Where.Condis, " AND "))
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, strings.Join(b.Recorder.Where.Statem, " "))
		b.Recorder.Const.Params = append(b.Recorder.Const.Params, b.Recorder.Where.Params...)
	}
	return b
}

// parseOrder 生成最终 Const (Recorder.Order 到 Recorder.Const)
func (b *MysqlBuilder) parseOrder() *MysqlBuilder {
	if b.Recorder.Order != "" {
		b.Recorder.Const.Condis = append(b.Recorder.Const.Condis, b.Recorder.Order)
		b.Recorder.Const.Statem = append(b.Recorder.Const.Statem, b.Recorder.Order)
	}
	return b
}

// ---------- parse end
// ---------- Get start
// 返回预查询记录器中的 query
func (b *MysqlBuilder) GetPreStmt() []string {
	return b.Recorder.Const.Condis
}

// 返回预查询参数列表
func (b *MysqlBuilder) GetPreArgs() []any {
	return b.Recorder.Const.Params
}

// Deprecated: 返回非安全的SQL语句, 仅用于日志排查, 禁止执行
func (b *MysqlBuilder) GetStrStmt() []string {
	return b.Recorder.Const.Statem
}

// 返回记录器记录的错误
func (b *MysqlBuilder) GetErr() []error {
	return b.Recorder.Error
}

// ---------- Get end
