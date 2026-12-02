package main

import (
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

// OrderController MVC 控制器: 取参 -> 调服务 -> 选视图
type OrderController struct {
	Svc *OrderService
}

// List 订单列表
func (c *OrderController) List(ctx *mvc.Context) (any, error) {
	orders := c.Svc.List()
	if view.WantsJSON(ctx.Request) {
		return orders, nil
	}
	return mvc.ViewData{
		Template: "order/list",
		Data: map[string]any{
			"Title":  "订单列表",
			"Orders": orders,
			"Total":  c.Svc.Total(),
		},
	}, nil
}

// Detail 订单详情
func (c *OrderController) Detail(ctx *mvc.Context) (any, error) {
	order, err := c.Svc.Detail(ctx.Arg(0))
	if err != nil {
		return nil, err
	}
	if view.WantsJSON(ctx.Request) {
		return order, nil
	}
	return mvc.ViewData{
		Template: "order/detail",
		Data: map[string]any{
			"Title": order.Name,
			"Order": order,
		},
	}, nil
}

// Create 创建订单(POST 表单或 JSON)
func (c *OrderController) Create(ctx *mvc.Context) (any, error) {
	var form struct {
		Name   string `json:"name"`
		Amount int64  `json:"amount"`
	}
	if err := ctx.Bind(&form); err != nil {
		return nil, core.ErrBadRequest("参数格式错误", err)
	}

	order, err := c.Svc.Place(form.Name, form.Amount)
	if err != nil {
		return nil, err
	}
	if view.WantsJSON(ctx.Request) {
		return order, nil
	}
	return mvc.Redirect{URL: "/en/order/detail/" + order.Id, Code: 302}, nil
}
