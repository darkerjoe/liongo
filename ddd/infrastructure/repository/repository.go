// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Repository 存储库接口与实现
// +----------------------------------------------------------------------
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/domain/model"
	domainrepository "github.com/darkerjoe/liongo/ddd/domain/repository"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/internal/x/tools"
)

// ErrVersionConflict means an aggregate update was attempted with a stale
// optimistic version.
var ErrVersionConflict = errors.New("repository: version conflict")

type Repository interface {
	// ById 根据 id 返回实体实例
	ById(id string, model model.EntityModel) (model.Entity, error)
	// Search 条件查询
	Search(condition []core.DbCondition, model model.EntityModel) ([]model.Entity, error)
	// Save 在同一事务内保存聚合和事件；传入 projections 时执行同步投影并推进 checkpoint.
	Save(ctx context.Context, entity model.Entity, projections ...projection.Projection) error
	// NextPid 返回下一个主键ID
	NextPid() int
	// NextUid 返回下一个外键ID
	NextUid() string
}

// RepositoryFactory 存储库工厂类
// 表名与主键列在构造时绑定, 因此 Repository 接口无需传入表名
type RepositoryFactory struct {
	Db          core.Db                    // 数据库连接
	Table       string                     // 表名
	Pid         string                     // 主键列名, 默认 "id"
	EventStore  eventstore.Store           // 事件流存储；有事件时必须提供
	Checkpoints projection.CheckpointStore // 同步投影 checkpoint；有 projection 时需要
}

// 架构函数
func NewRepositoryFactory(db core.Db, table string) *RepositoryFactory {
	ins := &RepositoryFactory{Db: db, Table: table}
	return ins
}

// 编译期断言: 实现必须满足 Repository 接口
var _ Repository = (*RepositoryFactory)(nil)

var _ domainrepository.Repository = (*RepositoryFactory)(nil)

// SaveAggregate implements the domain repository port. Event-stream and
// synchronous-projection integration remain available through Save.
func (r *RepositoryFactory) SaveAggregate(ctx context.Context, entity model.Entity) error {
	return r.Save(ctx, entity)
}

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
	entity, err := em.ScanRow(row)
	if err != nil {
		return nil, err
	}
	restoreEntityVersion(entity)
	return entity, nil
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
	entities, err := em.ScanRows(rows)
	if err != nil {
		return nil, err
	}
	for _, entity := range entities {
		restoreEntityVersion(entity)
	}
	return entities, nil
}

// Save 保存聚合，并在同一事务中追加事件。
// projections 为空时为事件流异步模式；传入 projections 时为显式同步投影模式。
// versioned 聚合必须把 version 放入 EntityAttr；新聚合 version=0 执行 Insert，
// 已存在聚合使用 (pid, version) 乐观锁 Update。
func (r *RepositoryFactory) Save(ctx context.Context, entity model.Entity, projections ...projection.Projection) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if entity == nil {
		return errors.New("repository: entity is nil")
	}
	if err := r.ensure(); err != nil {
		return err
	}
	originalAttrs := entity.GetEntityAttr()
	if len(originalAttrs) == 0 {
		return errors.New("repository: entity attributes are empty")
	}
	data := cloneAttrs(originalAttrs)

	events := entity.GetEvents()
	if len(events) > 0 && r.EventStore == nil {
		return errors.New("repository: event store is nil for entity with events")
	}
	if len(events) > 0 && len(projections) > 0 && r.Checkpoints == nil {
		return errors.New("repository: checkpoint store is nil for synchronous projections")
	}

	rawVersion, hasVersion := data["version"]
	currentVersion := entity.GetVersion()
	if hasVersion {
		parsed, ok := int64Value(rawVersion)
		if !ok {
			return errors.New("repository: version attribute must be numeric")
		}
		if currentVersion == 0 {
			currentVersion = parsed
		} else if currentVersion != parsed {
			return fmt.Errorf("repository: entity version %d does not match version attribute %d", currentVersion, parsed)
		}
	} else if currentVersion > 0 {
		return errors.New("repository: version attribute is required for an existing aggregate")
	}
	if len(events) > 0 && !hasVersion {
		return errors.New("repository: event-bearing aggregate requires a version attribute")
	}

	nextVersion := int64(0)
	if hasVersion {
		nextVersion = currentVersion + 1
		data["version"] = nextVersion
	}

	var (
		envelopes []event.Envelope
		rootID    string
		stream    string
	)
	if len(events) > 0 {
		if id := entity.GetEntityId(); id != nil {
			rootID = id.GetId()
		}
		if rootID == "" {
			return errors.New("repository: root id is empty")
		}
		stream = event.StreamName(r.Table, rootID)
		envelopes = make([]event.Envelope, 0, len(events))
		for i := range events {
			envelope, err := event.EnvelopeFromEvent(events[i], rootID, r.Table, nextVersion)
			if err != nil {
				return fmt.Errorf("repository: event %d: %w", i, err)
			}
			envelopes = append(envelopes, envelope)
		}
	}

	run := func(db core.Db) error {
		db = db.SetContext(ctx)
		switch {
		case !hasVersion:
			// Legacy aggregates without a version attribute keep the old
			// insert-or-update behavior. They cannot publish domain events.
			if _, err := db.Table(r.Table).Save(data); err != nil {
				return err
			}
		case currentVersion == 0:
			if _, err := db.Table(r.Table).Insert(data); err != nil {
				return err
			}
		default:
			id, ok := data[r.pid()]
			if !ok || isZeroValue(id) {
				return errors.New("repository: existing aggregate requires a primary key")
			}
			result, err := db.Table(r.Table).
				Where(map[string]any{r.pid(): id, "version": currentVersion}).
				Update(data)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if affected == 0 {
				return ErrVersionConflict
			}
		}
		if len(envelopes) == 0 {
			return nil
		}
		current, err := r.EventStore.CurrentVersion(ctx, stream)
		if err != nil {
			return err
		}
		records, err := r.EventStore.Append(ctx, db, stream, current, envelopes)
		if err != nil {
			return err
		}
		for _, p := range projections {
			if p == nil {
				return errors.New("repository: projection is nil")
			}
			name := p.Name()
			if name == "" {
				return errors.New("repository: projection name is empty")
			}
			for i := range records {
				if err := p.Apply(ctx, db, records[i]); err != nil {
					return err
				}
				if err := r.Checkpoints.Save(ctx, db, name, records[i].Position, ""); err != nil {
					return err
				}
			}
		}
		return nil
	}

	ownTx := true
	if checker, ok := r.Db.(interface{ InTransaction() bool }); ok && checker.InTransaction() {
		ownTx = false
	}
	var err error
	if ownTx {
		err = r.Db.Transaction(run)
	} else {
		err = run(r.Db)
	}
	if err != nil {
		return err
	}
	if ownTx {
		entity.ClearEvents()
		if hasVersion {
			entity.SetVersion(nextVersion)
			originalAttrs["version"] = nextVersion
		}
	}
	return nil
}

func cloneAttrs(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func isZeroValue(value any) bool {
	if value == nil {
		return true
	}
	switch v := value.(type) {
	case string:
		return v == ""
	case int:
		return v == 0
	case int8:
		return v == 0
	case int16:
		return v == 0
	case int32:
		return v == 0
	case int64:
		return v == 0
	case uint:
		return v == 0
	case uint8:
		return v == 0
	case uint16:
		return v == 0
	case uint32:
		return v == 0
	case uint64:
		return v == 0
	case float32:
		return v == 0
	case float64:
		return v == 0
	}
	return false
}

func int64Value(value any) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		return int64(v), true
	case uint8:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint64:
		return int64(v), true
	case float32:
		return int64(v), true
	case float64:
		return int64(v), true
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		return parsed, err == nil
	}
	return 0, false
}

func restoreEntityVersion(entity model.Entity) {
	if entity == nil {
		return
	}
	attrs := entity.GetEntityAttr()
	if attrs == nil {
		return
	}
	version, ok := int64Value(attrs["version"])
	if !ok {
		return
	}
	entity.SetVersion(version)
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
