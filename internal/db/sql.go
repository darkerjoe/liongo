// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Mysql 驱动
// +----------------------------------------------------------------------

package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/internal/db/builder"
	"github.com/darkerjoe/liongo/internal/db/internal"
	"github.com/darkerjoe/liongo/internal/x/maps"
	_ "github.com/go-sql-driver/mysql"
)

type SQL struct {
	internal.DriverParent
	opts       *internal.MysqlOpts // 驱动配置信息
	builder    core.DbBuilder
	dialect    dbkit.Dialect
	driverName string             // SQL 构建器
	TableInfo  internal.TableInfo // 库表信息
	tx         *sql.Tx            // 非 nil 时表示当前处于事务中
}

// execer 统一数据库执行器: *sql.DB 或 *sql.Tx
type execer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
	Prepare(query string) (*sql.Stmt, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

// conn 返回当前执行器(事务优先)
func (m *SQL) conn() execer {
	if m.tx != nil {
		return m.tx
	}
	return m.Db
}

// DialectName 返回当前驱动方言名。
func (m *SQL) DialectName() string {
	if m.dialect == nil {
		return "mysql"
	}
	return m.dialect.Name()
}

func (m *SQL) prepareQuery() (string, error) {
	if m.builder == nil {
		return "", errors.New("db: table is not selected")
	}
	return dbkit.Rebind(strings.Join(m.builder.GetPreStmt(), " "), m.dialect)
}

// 架构函数
// 支持两种配置方式:
//  1. argus = {"optpath": "conf/db.json"}  从 JSON 文件加载
//  2. argus = {"hostname":..., "database":..., ...}  直接传配置
func NewMysql(argus map[string]any) (*SQL, error) {
	ins := &SQL{opts: &internal.MysqlOpts{}, dialect: dbkit.MySQLDialect{}, driverName: "mysql"}

	// 1. 提取 optpath
	optpath := ""
	for key, val := range argus {
		if strings.ToLower(key) != "optpath" {
			continue
		}
		path, ok := val.(string)
		if !ok || path == "" {
			return nil, fmt.Errorf("db: optpath must be a non-empty string")
		}
		optpath = path
	}
	// 2. 加载配置
	switch {
	case optpath != "":
		if err := ins.LoadOpt(optpath, ins.opts); err != nil {
			return nil, fmt.Errorf("db: load option %q: %w", optpath, err)
		}
	case argus != nil:
		if err := maps.Map2Struct(argus, ins.opts); err != nil {
			return nil, fmt.Errorf("db: convert configuration: %w", err)
		}
	}
	// 3. 校验必填项
	if ins.opts.DSN == "" && (ins.opts.Database == "" || ins.opts.Username == "") {
		return nil, fmt.Errorf("db: database and username are required (or provide dsn)")
	}
	return ins.open()
}

// open 构建 DSN 并打开连接(惰性, 首次查询才真正建连)
func (m *SQL) open() (*SQL, error) {
	dsn := m.buildDSN()
	if m.driverName == "" {
		m.driverName = "mysql"
	}
	db, err := sql.Open(m.driverName, dsn)
	if err != nil {
		return nil, err
	}
	dbkit.ApplyPool(db, dbkit.PoolConfig{
		MaxOpenConns:    m.opts.MaxOpenConns,
		MaxIdleConns:    m.opts.MaxIdleConns,
		ConnMaxLifetime: time.Duration(m.opts.ConnMaxLifetimeSeconds) * time.Second,
	})
	m.Db = db
	return m, nil
}

// 测试架构函数 - 1
func NewSQL(driverName, dsn, schema string, dialect dbkit.Dialect) (*SQL, error) {
	return NewSQLWithPool(driverName, dsn, schema, dialect, dbkit.PoolConfig{})
}

// NewSQLWithPool 创建通用 database/sql 驱动并应用连接池配置。
func NewSQLWithPool(driverName, dsn, schema string, dialect dbkit.Dialect, pool dbkit.PoolConfig) (*SQL, error) {
	if driverName == "" || dsn == "" || dialect == nil {
		return nil, errors.New("db: driverName, dsn and dialect are required")
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	dbkit.ApplyPool(db, pool)
	ins := &SQL{
		opts:       &internal.MysqlOpts{DSN: dsn, Database: schema},
		dialect:    dialect,
		driverName: driverName,
	}
	ins.Db = db
	return ins, nil
}

func NewMysqlWithConf(opts *internal.MysqlOpts) (core.Db, error) {
	if opts == nil {
		return nil, fmt.Errorf("db: options is nil")
	}
	ins := &SQL{opts: opts, dialect: dbkit.MySQLDialect{}, driverName: "mysql"}
	return ins.open()
}

// 测试架构函数 - 2
func NewMysqlWithFile(optpath string) (core.Db, error) {
	if optpath == "" {
		return nil, fmt.Errorf("db: optpath cannot be empty")
	}
	ins := &SQL{opts: &internal.MysqlOpts{}, dialect: dbkit.MySQLDialect{}, driverName: "mysql"}
	if err := ins.LoadOpt(optpath, ins.opts); err != nil {
		return nil, fmt.Errorf("db: load option %q: %w", optpath, err)
	}
	return ins.open()
}

// SetContext 注册 context.Context
func (m *SQL) SetContext(ctx context.Context) core.Db {
	m.Ctx = ctx
	return m
}

// Clone 返回共享连接池的轻量副本
// 每个副本拥有独立的构建器状态, 可安全并发使用; 事务副本会共享同一个 tx
func (m *SQL) Clone() core.Db {
	return &SQL{
		DriverParent: internal.DriverParent{Db: m.Db, Ctx: m.Ctx},
		opts:         m.opts,
		dialect:      m.dialect,
		driverName:   m.driverName,
		tx:           m.tx,
	}
}

// Table 设置库表名称
// 此方法的参数是一个完整的表名, 与数据库真实表名一致
func (m *SQL) Table(name string) core.Db {
	if name == "" {
		panic("parameter name cannot be empty")
	}
	m.loadTableInfo(name)
	return m
}

// Name 设置库表名称
// 加上配置文件 prefix 的表名
func (m *SQL) Name(name string) core.Db {
	if name == "" || m.opts.Prefix == "" {
		panic("parameter name cannot be empty or not set table prefix")
	}
	m.loadTableInfo(m.opts.Prefix + name)
	return m
}

// loadTableInfo 读取表元数据并实例化构建器(带进程级缓存)
func (m *SQL) loadTableInfo(name string) {
	info, err := loadCachedTableInfo(m.DB(), m.opts.Database, name, m.dialect)
	if err != nil {
		panic(fmt.Errorf("db: load table %q meta: %w", name, err))
	}
	m.TableInfo = *info
	if len(m.TableInfo.Columns) == 0 {
		panic(fmt.Errorf("db: table %q not found in database %q", name, m.opts.Database))
	}
	m.builder = builder.NewBuilder(m.TableInfo, m.dialect)
}

// Field 查询字段
func (m *SQL) Field(field string) core.Db {
	m.builder.Field(field)
	return m
}

// Where 相等条件
func (m *SQL) Where(where map[string]any) core.Db {
	m.builder.Where(where)
	return m
}

// Condition 扩展条件
func (m *SQL) Condition(conditions []core.DbCondition) core.Db {
	m.builder.ConditionWhere(conditions)
	return m
}

// Data 更新数据
func (m *SQL) Data(data map[string]any) core.Db {
	m.builder.Data(data)
	return m
}

// Order 查询排序
func (m *SQL) Order(order map[string]string, optimize bool) core.Db {
	m.builder.Order(order, optimize)
	return m
}

// ExecContext executes a query on the current connection or transaction.
// It is used by infrastructure components that need transaction-aware raw SQL.
func (m *SQL) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return m.conn().ExecContext(ctx, query, args...)
}

// QueryContext executes a query returning rows on the current connection or transaction.
func (m *SQL) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return m.conn().QueryContext(ctx, query, args...)
}

// QueryRowContext executes a query returning one row on the current connection or transaction.
func (m *SQL) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if ctx == nil {
		ctx = context.Background()
	}
	return m.conn().QueryRowContext(ctx, query, args...)
}

// Find 单条结果查询
func (m *SQL) Find() (*sql.Row, error) {
	m.builder.Find()
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	args := m.builder.GetPreArgs()
	if m.Ctx != nil {
		return m.conn().QueryRowContext(m.Ctx, query, args...), nil
	}
	return m.conn().QueryRow(query, args...), nil
}

// Select 多条结果查询
func (m *SQL) Select() (*sql.Rows, error) {
	m.builder.Select()
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	if m.Ctx != nil {
		return m.conn().QueryContext(m.Ctx, query, m.builder.GetPreArgs()...)
	}
	return m.conn().Query(query, m.builder.GetPreArgs()...)
}

// Insert 新增
func (m *SQL) Insert(data map[string]any) (sql.Result, error) {
	m.builder.Insert(data)
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	if column := m.returningColumn(); column != "" {
		if returningQuery, ok := m.insertReturningQuery(query, column); ok {
			query = returningQuery
			var id int64
			var err error
			if m.Ctx != nil {
				err = m.conn().QueryRowContext(m.Ctx, query, m.builder.GetPreArgs()...).Scan(&id)
			} else {
				err = m.conn().QueryRow(query, m.builder.GetPreArgs()...).Scan(&id)
			}
			if err != nil {
				return nil, err
			}
			return insertResult{id: id, rows: 1}, nil
		}
	}
	if m.Ctx != nil {
		return m.conn().ExecContext(m.Ctx, query, m.builder.GetPreArgs()...)
	}
	return m.conn().Exec(query, m.builder.GetPreArgs()...)
}

type insertResult struct {
	id   int64
	rows int64
}

func (r insertResult) LastInsertId() (int64, error) { return r.id, nil }
func (r insertResult) RowsAffected() (int64, error) { return r.rows, nil }

func (m *SQL) insertReturningQuery(query, column string) (string, bool) {
	switch m.dialect.Name() {
	case "postgres", "sqlite":
		return query + " RETURNING " + m.dialect.Quote(column), true
	case "sqlserver":
		index := strings.Index(strings.ToUpper(query), "VALUES")
		if index < 0 {
			return query, false
		}
		return query[:index] + "OUTPUT INSERTED." + m.dialect.Quote(column) + " " + query[index:], true
	default:
		return query, false
	}
}

func (m *SQL) returningColumn() string {
	if !m.dialect.Capabilities().Returning || m.TableInfo.Pid == "" {
		return ""
	}
	column := strings.TrimSpace(strings.Split(m.TableInfo.Pid, ",")[0])
	if column == "" {
		return ""
	}
	columnType, ok := m.TableInfo.ColumnType(column)
	if !ok || !internal.IsIntegral(columnType) {
		return ""
	}
	return column
}

// Inserts 批量新增；按数据库参数上限自动分块。
func (m *SQL) Inserts(data []map[string]any) ([]int64, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("db: no data to insert")
	}
	columns := len(data[0])
	maxRows := m.maxBatchRows(columns)
	original := m.builder
	defer func() { m.builder = original }()
	var ids []int64
	for start := 0; start < len(data); start += maxRows {
		end := start + maxRows
		if end > len(data) {
			end = len(data)
		}
		m.builder = builder.NewBuilder(m.TableInfo, m.dialect)
		batchIDs, err := m.insertBatchRows(data[start:end])
		if err != nil {
			return nil, err
		}
		ids = append(ids, batchIDs...)
	}
	return ids, nil
}

func (m *SQL) maxBatchRows(columns int) int {
	if columns <= 0 {
		return 1
	}
	params := 65535
	switch m.dialect.Name() {
	case "sqlite":
		params = 999
	case "sqlserver":
		params = 2100
	}
	rows := params / columns
	if rows < 1 {
		return 1
	}
	return rows
}

func (m *SQL) insertBatchRows(data []map[string]any) (ids []int64, err error) {
	m.builder.Inserts(data)
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, err := m.prepareQuery()
	if err != nil {
		return nil, err
	}
	args := m.builder.GetPreArgs()
	column := m.returningColumn()
	if column != "" {
		if updated, ok := m.insertReturningQuery(query, column); ok {
			query = updated
			var rows *sql.Rows
			if m.Ctx != nil {
				rows, err = m.conn().QueryContext(m.Ctx, query, args...)
			} else {
				rows, err = m.conn().Query(query, args...)
			}
			if err != nil {
				return nil, err
			}
			defer rows.Close()
			for rows.Next() {
				var id int64
				if err := rows.Scan(&id); err != nil {
					return nil, err
				}
				ids = append(ids, id)
			}
			return ids, rows.Err()
		}
	}
	var result sql.Result
	if m.Ctx != nil {
		result, err = m.conn().ExecContext(m.Ctx, query, args...)
	} else {
		result, err = m.conn().Exec(query, args...)
	}
	if err != nil {
		return nil, err
	}
	first, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	for i := int64(0); i < affected; i++ {
		ids = append(ids, first+i)
	}
	return ids, nil
}

// Update SQL更新操作
func (m *SQL) Update(data map[string]any) (sql.Result, error) {
	m.builder.Update(data)
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	if m.Ctx != nil {
		return m.conn().ExecContext(m.Ctx, query, m.builder.GetPreArgs()...)
	}
	return m.conn().Exec(query, m.builder.GetPreArgs()...)
}

// Delete SQL删除操作
func (m *SQL) Delete(id []int) (sql.Result, error) {
	m.builder.Delete(id)
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	if m.Ctx != nil {
		return m.conn().ExecContext(m.Ctx, query, m.builder.GetPreArgs()...)
	}
	return m.conn().Exec(query, m.builder.GetPreArgs()...)
}

// Save 自动识别保存数据
// 主键存在且非零值时更新, 否则新增(零值主键会被移除, 交给数据库自增)
func (m *SQL) Save(data map[string]any) (sql.Result, error) {
	isUpdate := false
	for key, val := range data {
		if m.TableInfo.IsPid(key) && !isZeroValue(val) {
			isUpdate = true
			break
		}
	}
	if isUpdate {
		return m.Update(data)
	}

	// 新增: 去掉零值主键, 避免显式写入 0/空串
	insertData := data
	for key, val := range data {
		if m.TableInfo.IsPid(key) && isZeroValue(val) {
			insertData = make(map[string]any, len(data)-1)
			for k, v := range data {
				if k != key {
					insertData[k] = v
				}
			}
			break
		}
	}
	return m.Insert(insertData)
}

// isZeroValue 判断主键是否为零值
func isZeroValue(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		return rv.Len() == 0
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	}
	return false
}

// Inc 自增更新
func (m *SQL) Inc(column string, sep int) (sql.Result, error) {
	m.builder.Inc(column, sep)
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	if m.Ctx != nil {
		return m.conn().ExecContext(m.Ctx, query, m.builder.GetPreArgs()...)
	}
	return m.conn().Exec(query, m.builder.GetPreArgs()...)
}

// Dec 自减更新
func (m *SQL) Dec(column string, sep int) (sql.Result, error) {
	m.builder.Dec(column, sep)
	if len(m.builder.GetErr()) != 0 {
		return nil, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return nil, bindErr
	}
	if m.Ctx != nil {
		return m.conn().ExecContext(m.Ctx, query, m.builder.GetPreArgs()...)
	}
	return m.conn().Exec(query, m.builder.GetPreArgs()...)
}

// Transaction 在事务中执行 fn
// fn 返回 error 回滚, 返回 nil 提交; 不支持嵌套事务
// 事务内请重新调用 Table() 获取构建器
func (m *SQL) Transaction(fn func(tx core.Db) error) error {
	if m.tx != nil {
		return errors.New("db: nested transaction is not supported")
	}
	if fn == nil {
		return errors.New("db: transaction callback is nil")
	}
	ctx := m.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	tx, err := m.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	child := &SQL{opts: m.opts, TableInfo: m.TableInfo, dialect: m.dialect, driverName: m.driverName, tx: tx}
	child.Db = m.Db
	child.Ctx = m.Ctx
	if m.TableInfo.Name != "" {
		child.builder = builder.NewBuilder(m.TableInfo, m.dialect)
	}
	if err := fn(child); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

// Limit 限制返回条数
func (m *SQL) Limit(limit int) core.Db {
	m.builder.Limit(limit)
	return m
}

// Offset 跳过前 N 条
func (m *SQL) Offset(offset int) core.Db {
	m.builder.Offset(offset)
	return m
}

// Count 返回满足条件的记录总数
func (m *SQL) Count() (int64, error) {
	m.builder.Count()
	if len(m.builder.GetErr()) != 0 {
		return 0, fmt.Errorf("%v", m.builder.GetErr())
	}
	query, bindErr := m.prepareQuery()
	if bindErr != nil {
		return 0, bindErr
	}
	args := m.builder.GetPreArgs()
	var row *sql.Row
	if m.Ctx != nil {
		row = m.conn().QueryRowContext(m.Ctx, query, args...)
	} else {
		row = m.conn().QueryRow(query, args...)
	}
	var total int64
	if err := row.Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

// Reset 清空当前构建器的条件/数据/排序/错误
func (m *SQL) Reset() core.Db {
	if m.builder != nil && m.TableInfo.Name != "" {
		m.builder = builder.NewBuilder(m.TableInfo, m.dialect)
	}
	return m
}

// Close 关闭连接; 事务对象则回滚未提交事务
func (m *SQL) Close() error {
	if m.tx != nil {
		return m.tx.Rollback()
	}
	return m.DriverParent.Close()
}

// InTransaction 报告当前是否处于事务中
func (m *SQL) InTransaction() bool {
	return m.tx != nil
}

// QueryTester 查询测试器
// "root:xuzhichao@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=Local&...",
func (m *SQL) buildDSN() string {
	if m.opts.DSN != "" {
		// 解析 DSN 到配置
		m.dsnToConfig(m.opts.DSN)
		return m.opts.DSN
	}

	hostname := "127.0.0.1"
	hostport := "3306"

	if m.opts.Hostname != "" {
		hostname = m.opts.Hostname
	}
	if m.opts.Hostport != "" {
		hostport = m.opts.Hostport
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s",
		m.opts.Username,
		m.opts.Password,
		hostname,
		hostport,
		m.opts.Database,
	)

	if len(m.opts.Parames) != 0 {
		dsn += "?"
		for i := 0; i < len(m.opts.Parames); i += 2 {
			if i == 0 {
				dsn = dsn + m.opts.Parames[i] + "=" + m.opts.Parames[i+1]
			} else {
				dsn = dsn + "&" + m.opts.Parames[i] + "=" + m.opts.Parames[i+1]
			}
		}
	}

	return dsn
}

// dsnToConfig 解析 DSN 到配置项
func (m *SQL) dsnToConfig(dsn string) {
	user, passwd, host, port, dbname, params, err := internal.ParseMysqlDSN(dsn)
	if err != nil {
		return
	}
	m.opts.Username = user
	m.opts.Password = passwd
	m.opts.Hostname = host
	m.opts.Hostport = port
	m.opts.Database = dbname
	for key, val := range params {
		m.opts.Parames = append(m.opts.Parames, key)
		m.opts.Parames = append(m.opts.Parames, val)
	}
}
