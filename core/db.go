// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Db 数据库操作对象接口
// +----------------------------------------------------------------------
package core

import (
	"context"
	"database/sql"
	"fmt"
)

type Db interface {
	// DB 返回 sql.DB 对象
	DB() *sql.DB
	// ConnTester 连接状态测试
	// 可通过判断 err 是否为 nil 来确定连接是否成功, 成功时返回值为 nil
	ConnTester() error
	// Close 关闭 DB 连接
	// 在执行完毕之后必须调用此方法关闭连接
	Close() error
	// SetContext 注册 context.Context
	// 框架以 ctx 是否为 nil 确定是否使用 context 的方法执行 SQL query.
	SetContext(ctx context.Context) Db
	// Table 设置库表名称
	// 此方法的参数是一个完整的表名, 与数据库真实表名一致
	Table(name string) Db
	// Name 设置库表名称
	// 加上配置文件 prefix 的表名
	Name(name string) Db
	// Field 定义SQL查询字段.
	Field(field string) Db
	// Where 定义相等键值对的SQL查询条件
	Where(where map[string]any) Db
	// Condition 定义SQL查询扩展条件
	// 使用自定义的扩展字段衍生的更复杂的查询条件
	Condition(conditions []DbCondition) Db
	// Data 定义更新SQL数据
	Data(data map[string]any) Db
	// Order 定义SQL查询排序字段
	// optimize 参数表示是否根据实际情况对排序定义进行优化, 为 true 时生效.
	Order(order map[string]string, optimize bool) Db
	// Find 单条结果查询
	Find() (*sql.Row, error)
	// Select 多条结果查询
	Select() (*sql.Rows, error)
	// Insert 新增
	Insert(data map[string]any) (sql.Result, error)
	// Inserts 批量新增
	// 返回新增的主键列表
	Inserts(data []map[string]any) (ids []int64, err error)
	// Update SQL更新操作
	Update(data map[string]any) (sql.Result, error)
	// Delete SQL删除操作
	Delete(id []int) (sql.Result, error)
	// Save 自动识别保存数据
	// 确定是否新增还是更新数据, 以写入数据中是否存在主键数据为依据
	Save(data map[string]any) (sql.Result, error)
	// Inc 自增更新
	Inc(column string, sep int) (sql.Result, error)
	// Dec 自减更新
	Dec(column string, sep int) (sql.Result, error)
	// Transaction 在事务中执行 fn
	// fn 返回 error 时回滚, 返回 nil 时提交; 不支持嵌套
	// 事务内请重新调用 Table() 获取构建器(构建器有状态)
	Transaction(fn func(tx Db) error) error
	// Limit 限制返回条数, <=0 表示不限制
	Limit(limit int) Db
	// Offset 跳过前 N 条
	Offset(offset int) Db
	// Count 返回满足条件的记录总数
	Count() (int64, error)
	// Reset 清空当前构建器的条件/数据/排序/错误
	Reset() Db
}

// DbCondition SQL查询扩展条件接口
type DbCondition interface {
	// SQL 处理字符串值
	BuildStrSql() string
	// SQL 预处理键值对
	BuildPreSql() (condis []string, params []any)
}

// DbBuilder SQL构建器接口
// DialectNamer 可选：暴露驱动方言名，供迁移等基础设施使用。
type DialectNamer interface {
	DialectName() string
}

type DbBuilder interface {
	// Field 查询字段
	Field(field string) DbBuilder
	// Where 相等条件
	Where(where map[string]any) DbBuilder
	// ConditionWhere 扩展条件
	ConditionWhere(conditions []DbCondition) DbBuilder
	// Data 更新数据
	Data(data map[string]any) DbBuilder
	// Order 查询排序
	Order(order map[string]string, optimize bool) DbBuilder
	// Find 单条查找
	Find() DbBuilder
	// Select 多条查找
	Select() DbBuilder
	// Insert 新增
	Insert(data map[string]any) DbBuilder
	// Inserts 新增多条
	Inserts(data []map[string]any) DbBuilder
	// Update 更新
	Update(data map[string]any) DbBuilder
	// Inc 自增更新
	Inc(column string, sep int) DbBuilder
	// Dec 自减更新
	Dec(column string, sep int) DbBuilder
	// Delete 删除
	Delete(id []int) DbBuilder
	// Limit 限制返回条数
	Limit(limit int) DbBuilder
	// Offset 跳过前 N 条
	Offset(offset int) DbBuilder
	// Count 构建 COUNT(*) 查询
	Count() DbBuilder
	// 返回预查询记录器中的 query
	GetPreStmt() []string
	// 返回预查询参数列表
	GetPreArgs() []any
	// Deprecated: 返回非安全的SQL语句, 仅用于日志排查, 禁止执行
	GetStrStmt() []string
	// 返回记录器记录的错误
	GetErr() []error
}

// ----- 注册 DB 组件
// DbFactory 工厂函数类型：接收配置，返回组件实例
type DbFactory func(config map[string]any) (Db, error)

// dbStore 组件注册存储
var dbStore = make(map[string]DbFactory)

// RegisterDb 注册组件
func RegisterDb(name string, factory DbFactory) {
	if _, exists := dbStore[name]; exists {
		panic(fmt.Sprintf("the Db component %s already registered", name))
	}
	dbStore[name] = factory
}

// NewDb 选择多语言组件并返回实例化对象
func NewDb(name string, config map[string]any) (Db, error) {
	if fn, ok := dbStore[name]; ok {
		return fn(config)
	}
	return nil, fmt.Errorf("the Db component %s not found", name)
}
