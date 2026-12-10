package main

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/model"
)

// OrderDTO 对外输出的订单数据
type OrderDTO struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// OrderPage 分页结果
type OrderPage struct {
	Items []OrderDTO `json:"items"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Size  int        `json:"size"`
	Pages int        `json:"pages"`
}

// OrderRepository 领域仓储端口, 由 infra 层实现
type OrderRepository interface {
	List(ctx context.Context, page, size int) (OrderPage, error)
	Find(ctx context.Context, id string) (OrderDTO, error)
	Save(ctx context.Context, order *Order) error
	Delete(ctx context.Context, id string) error
}

// OrderService 应用服务: 编排领域对象与仓储, 返回 DTO
type OrderService struct {
	repo      OrderRepository
	publisher model.Publisher
}

// NewOrderService 创建应用服务
func NewOrderService(repo OrderRepository, publisher model.Publisher) *OrderService {
	return &OrderService{repo: repo, publisher: publisher}
}

// List 分页查询
func (s *OrderService) List(ctx context.Context, page, size int) (OrderPage, error) {
	return s.repo.List(ctx, page, size)
}

// Detail 查询详情
func (s *OrderService) Detail(ctx context.Context, id string) (OrderDTO, error) {
	return s.repo.Find(ctx, id)
}

// Place 创建订单
func (s *OrderService) Place(ctx context.Context, name string, amount int64) (OrderDTO, error) {
	if name == "" {
		return OrderDTO{}, core.ErrBadRequest("商品名不能为空", nil)
	}
	if amount <= 0 {
		return OrderDTO{}, core.ErrBadRequest("金额必须大于 0", nil)
	}

	order, err := NewOrder(name, amount, s.publisher)
	if err != nil {
		return OrderDTO{}, err
	}
	if err := s.repo.Save(ctx, order); err != nil {
		return OrderDTO{}, err
	}
	return toDTO(order), nil
}

// Delete 删除订单(软删除)
func (s *OrderService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func toDTO(order *Order) OrderDTO {
	return OrderDTO{
		Id:        order.Id,
		Name:      order.Name,
		Amount:    order.Amount,
		Status:    order.Status,
		CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
