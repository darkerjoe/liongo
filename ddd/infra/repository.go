// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Repository 存储库接口
// +----------------------------------------------------------------------
package infra

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/ddd/model"
	"github.com/darkerjoe/liongo/v8/internal/x/tools"
)

type Repository interface {
	// ById 根据 id 返回实体实例
	ById(id string, model model.EntityModel) (model.Entity, error)
	// Search 条件查询
	Search(condition []core.DbCondition, model model.EntityModel) ([]model.Entity, error)
	// Save 实体保存
	Save(entity model.Entity, projection Projection) []error
	// NextPid 返回下一个主键ID
	NextPid() int
	// NextUid 返回下一个外键ID
	NextUid() string
}

// RepositoryFactory 存储库工厂类
// 表名与主键列在构造时绑定, 因此 Repository 接口无需传入表名
type RepositoryFactory struct {
	Db    core.Db // 数据库连接
	Table string  // 表名
	Pid   string  // 主键列名, 默认 "id"
}

// 架构函数
func NewRepositoryFactory(db core.Db, table string) *RepositoryFactory {
	ins := &RepositoryFactory{Db: db, Table: table}
	return ins
}

// 编译期断言: 实现必须满足 Repository 接口
var _ Repository = (*RepositoryFactory)(nil)

// pid 返回有效的主键列名
func (r *RepositoryFactory) pid() string {
	if r.Pid != "" {
		return r.Pid
	}
	return "id"
}

// ensure 校验工厂状态
func (r *RepositoryFactory) ensure() error {
	if r.Db == nil {
		return errors.New("repository: db is nil")
	}
	if r.Table == "" {
		return errors.New("repository: table is empty")
	}
	return nil
}

// ById 根据 id 返回实体实例
func (r *RepositoryFactory) ById(id string, em model.EntityModel) (model.Entity, error) {
	if err := r.ensure(); err != nil {
		return nil, err
	}
	if em == nil {
		return nil, errors.New("repository: entity model is nil")
	}
	row, err := r.Db.Table(r.Table).Where(map[string]any{r.pid(): id}).Find()
	if err != nil {
		return nil, err
	}
	return em.ScanRow(row)
}

// Search 条件查询
func (r *RepositoryFactory) Search(condition []core.DbCondition, em model.EntityModel) ([]model.Entity, error) {
	if err := r.ensure(); err != nil {
		return nil, err
	}
	if em == nil {
		return nil, errors.New("repository: entity model is nil")
	}
	rows, err := r.Db.Table(r.Table).Condition(condition).Select()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return em.ScanRows(rows)
}

// Save 实体保存
// 在事务内执行: 先投影, 再按主键是否存在决定 Update/Insert;
// 若当前 Db 已在事务中, 则直接复用该事务
func (r *RepositoryFactory) Save(entity model.Entity, projection Projection) []error {
	if entity == nil {
		return []error{errors.New("repository: entity is nil")}
	}
	if err := r.ensure(); err != nil {
		return []error{err}
	}

	data := entity.GetEntityAttr()
	if len(data) == 0 {
		return []error{errors.New("repository: entity attributes are empty")}
	}

	run := func(db core.Db) error {
		// 1. 投影: 把领域事件转换为读模型/副作用
		if projection != nil {
			var errs []error
			for name, err := range projection.Project(projection, entity) {
				if err != nil {
					errs = append(errs, fmt.Errorf("repository: project %s: %w", name, err))
				}
			}
			if len(errs) != 0 {
				return errors.Join(errs...)
			}
		}
		// 2. 落库: 数据中含主键时走 Update, 否则 Insert
		_, err := db.Table(r.Table).Save(data)
		return err
	}

	// 已在事务中则直接执行, 避免嵌套事务
	if checker, ok := r.Db.(interface{ InTransaction() bool }); ok && checker.InTransaction() {
		if err := run(r.Db); err != nil {
			return []error{err}
		}
		return nil
	}

	if err := r.Db.Transaction(run); err != nil {
		return []error{err}
	}
	return nil
}

// NextPid 返回下一个主键ID
// 通过 "ORDER BY pid DESC LIMIT 1" 取当前最大值, 空表返回 1
func (r *RepositoryFactory) NextPid() int {
	if r.ensure() != nil {
		return 0
	}
	row, err := r.Db.Table(r.Table).
		Field(r.pid()).
		Order(map[string]string{r.pid(): "DESC"}, false).
		Find()
	if err != nil {
		return 0
	}
	var maxId sql.NullInt64
	if err := row.Scan(&maxId); err != nil || !maxId.Valid {
		return 1
	}
	return int(maxId.Int64) + 1
}

// 返回新的外键ID
func (r *RepositoryFactory) NextUid() string {
	newUid, err := tools.BuildUid(7)
	if err != nil {
		return ""
	}
	return newUid
}
