package main

import (
	"sort"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/model"
)

// OrderDTO 对外输出的订单数据(不暴露领域实体)
type OrderDTO struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// OrderService 应用服务: 编排领域对象, 返回 DTO
type OrderService struct {
	mu        sync.RWMutex
	orders    map[string]*Order
	publisher model.Publisher
}

// NewOrderService 创建应用服务并预置两条示例数据
func NewOrderService(publisher model.Publisher) *OrderService {
	service := &OrderService{
		orders:    make(map[string]*Order),
		publisher: publisher,
	}
	for _, seed := range []struct {
		name   string
		amount int64
	}{
		{"键盘", 399},
		{"显示器", 1999},
	} {
		order, err := NewOrder(seed.name, seed.amount, publisher)
		if err != nil {
			panic(err)
		}
		service.orders[order.Id] = order
	}
	return service
}

// List 返回全部订单, 按创建时间倒序
func (s *OrderService) List() []OrderDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]OrderDTO, 0, len(s.orders))
	for _, order := range s.orders {
		list = append(list, toDTO(order))
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	return list
}

// Detail 按 ID 查询订单
func (s *OrderService) Detail(id string) (OrderDTO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, ok := s.orders[id]
	if !ok {
		return OrderDTO{}, core.ErrNotFound("订单不存在", nil)
	}
	return toDTO(order), nil
}

// Place 创建订单
func (s *OrderService) Place(name string, amount int64) (OrderDTO, error) {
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

	s.mu.Lock()
	s.orders[order.Id] = order
	s.mu.Unlock()
	return toDTO(order), nil
}

// Total 返回订单总金额
func (s *OrderService) Total() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var total int64
	for _, order := range s.orders {
		total += order.Amount
	}
	return total
}

func toDTO(order *Order) OrderDTO {
	return OrderDTO{
		Id:        order.Id,
		Name:      order.Name,
		Amount:    order.Amount,
		Status:    order.Status,
		CreatedAt: order.CreatedAt,
	}
}
