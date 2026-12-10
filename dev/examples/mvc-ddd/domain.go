package main

import (
	"time"

	"github.com/darkerjoe/liongo/ddd/event"
	"github.com/darkerjoe/liongo/ddd/model"
)

// Order 订单聚合根
type Order struct {
	model.EntityBase
	Id        string
	Name      string
	Amount    int64
	Status    string
	CreatedAt time.Time
}

// NewOrder 创建订单并记录/发布 OrderPlaced 事件
func NewOrder(name string, amount int64, publisher model.Publisher) (*Order, error) {
	order := &Order{
		Name:      name,
		Amount:    amount,
		Status:    "created",
		CreatedAt: time.Now(),
	}
	order.Initialize(order.attributes(), publisher)
	if id, ok := order.NewEntityId(); ok {
		order.EntityId = id
		order.Id = id.GetId()
	}
	if err := order.Place(); err != nil {
		return nil, err
	}
	return order, nil
}

func (o *Order) attributes() map[string]any {
	return map[string]any{
		"id":         o.Id,
		"name":       o.Name,
		"amount":     o.Amount,
		"status":     o.Status,
		"created_at": o.CreatedAt,
	}
}

// Place 记录并发布订单创建事件
func (o *Order) Place() error {
	ev := OrderPlaced{
		EventEnv: event.EventEnv{OccurredOn: time.Now()},
		OrderId:  o.Id,
		Name:     o.Name,
		Amount:   o.Amount,
		Status:   o.Status,
	}
	return o.RecordAndPublisherEvent(o, ev, true)
}

// ApplyOrderPlaced 事件回调(由 RecordAndPublisherEvent 反射调用)
func (o *Order) ApplyOrderPlaced(ev event.Event) {
	placed := ev.(OrderPlaced)
	o.Status = placed.Status
}

// OrderPlaced 订单已创建事件
type OrderPlaced struct {
	event.EventEnv
	OrderId string
	Name    string
	Amount  int64
	Status  string
}

// GetName 事件名必须与类型名一致
func (e OrderPlaced) GetName() string { return "OrderPlaced" }

// GetDesc 事件描述
func (e OrderPlaced) GetDesc() string { return "订单已创建" }

// GetAttr 事件携带的实体数据
func (e OrderPlaced) GetAttr() any {
	return map[string]any{
		"orderId": e.OrderId,
		"name":    e.Name,
		"amount":  e.Amount,
	}
}

// GetOccurredOn 事件发生时间
func (e OrderPlaced) GetOccurredOn() time.Time { return e.OccurredOn }

// OrderCreatedLogger 订单创建日志订阅者
type OrderCreatedLogger struct{}

// GetName 订阅器名称
func (OrderCreatedLogger) GetName() string { return "order-created-logger" }

// GetDesc 订阅器描述
func (OrderCreatedLogger) GetDesc() string { return "打印订单创建事件" }

// Handler 订阅器入口
func (OrderCreatedLogger) Handler(ev event.Event) error {
	placed := ev.(OrderPlaced)
	println("[event] OrderPlaced:", placed.OrderId, placed.Name, placed.Amount)
	return nil
}

var _ model.Subscriber = OrderCreatedLogger{}
