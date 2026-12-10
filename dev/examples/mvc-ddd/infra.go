package main

import (
	"context"
	"errors"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/orm"
)

// orderRow 持久化模型, 与领域实体分离
type orderRow struct {
	Id        string     `db:"id" pk:"true"`
	Name      string     `db:"name"`
	Amount    int64      `db:"amount"`
	Status    string     `db:"status"`
	CreatedAt time.Time  `db:"created_at" created:"true"`
	UpdatedAt time.Time  `db:"updated_at" updated:"true"`
	DeletedAt *time.Time `db:"deleted_at" soft:"true"`
}

// mysqlOrderRepository 基于 ORM 的仓储实现
type mysqlOrderRepository struct {
	repo *orm.Repository[orderRow]
}

// NewMysqlOrderRepository 创建仓储
func NewMysqlOrderRepository(db core.Db) (*mysqlOrderRepository, error) {
	repo, err := orm.New[orderRow](db, "demo_orders")
	if err != nil {
		return nil, err
	}
	return &mysqlOrderRepository{repo: repo}, nil
}

// List 分页查询
func (r *mysqlOrderRepository) List(ctx context.Context, page, size int) (OrderPage, error) {
	result, err := r.repo.Query().
		Order("created_at", "DESC").
		Page(page, size).
		Paginate(ctx)
	if err != nil {
		return OrderPage{}, err
	}

	items := make([]OrderDTO, 0, len(result.List))
	for _, row := range result.List {
		items = append(items, rowToDTO(row))
	}
	return OrderPage{
		Items: items,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.Size,
		Pages: result.Pages,
	}, nil
}

// Find 按主键查询
func (r *mysqlOrderRepository) Find(ctx context.Context, id string) (OrderDTO, error) {
	row, err := r.repo.Find(ctx, id)
	if errors.Is(err, orm.ErrNotFound) {
		return OrderDTO{}, core.ErrNotFound("订单不存在", err)
	}
	if err != nil {
		return OrderDTO{}, err
	}
	return rowToDTO(*row), nil
}

// Save 新增订单
func (r *mysqlOrderRepository) Save(ctx context.Context, order *Order) error {
	row := &orderRow{
		Id:        order.Id,
		Name:      order.Name,
		Amount:    order.Amount,
		Status:    order.Status,
		CreatedAt: order.CreatedAt,
	}
	return r.repo.Create(ctx, row)
}

// Delete 软删除
func (r *mysqlOrderRepository) Delete(ctx context.Context, id string) error {
	affected, err := r.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return core.ErrNotFound("订单不存在", nil)
	}
	return nil
}

func rowToDTO(row orderRow) OrderDTO {
	return OrderDTO{
		Id:        row.Id,
		Name:      row.Name,
		Amount:    row.Amount,
		Status:    row.Status,
		CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
