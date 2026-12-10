package main

import (
	"strconv"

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
	page, _ := strconv.Atoi(ctx.Query("page"))
	if page <= 0 {
		page = 1
	}
	result, err := c.Svc.List(ctx.Request.Ctx(), page, 10)
	if err != nil {
		return nil, err
	}
	if view.WantsJSON(ctx.Request) {
		return result, nil
	}

	var total int64
	for _, item := range result.Items {
		total += item.Amount
	}
	prev, next := result.Page-1, result.Page+1
	if prev < 1 {
		prev = 1
	}
	if next > result.Pages {
		next = result.Pages
	}
	if next < 1 {
		next = 1
	}
	return mvc.ViewData{
		Template: "order/list",
		Data: map[string]any{
			"Title":   "订单列表",
			"Page":    result,
			"Total":   total,
			"Prev":    prev,
			"Next":    next,
			"HasPrev": result.Page > 1,
			"HasNext": result.Page < result.Pages,
		},
	}, nil
}

// Detail 订单详情
func (c *OrderController) Detail(ctx *mvc.Context) (any, error) {
	order, err := c.Svc.Detail(ctx.Request.Ctx(), ctx.Arg(0))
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

	order, err := c.Svc.Place(ctx.Request.Ctx(), form.Name, form.Amount)
	if err != nil {
		return nil, err
	}
	if view.WantsJSON(ctx.Request) {
		return order, nil
	}
	return mvc.Redirect{URL: "/en/order/detail/" + order.Id, Code: 302}, nil
}

// Delete 删除订单
func (c *OrderController) Delete(ctx *mvc.Context) (any, error) {
	if err := c.Svc.Delete(ctx.Request.Ctx(), ctx.Arg(0)); err != nil {
		return nil, err
	}
	if view.WantsJSON(ctx.Request) {
		return mvc.NoContent{}, nil
	}
	return mvc.Redirect{URL: "/en/order/list", Code: 302}, nil
}
