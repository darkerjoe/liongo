// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection 投影接口
// +----------------------------------------------------------------------
package infra

import (
	"fmt"
	"reflect"

	"github.com/darkerjoe/liongo/v8/ddd/event"
	"github.com/darkerjoe/liongo/v8/ddd/model"
)

type Projection interface {
	// 投影执行入口
	// @param  current ICqrsProjection 当前投影类
	// @param  entity  iface.Entity    领域聚合根实体接口实现者
	// 返回一个键为领域事件名称(event.Name)和执行结果的 error, error = nil 时表示正常
	Project(current Projection, entity model.Entity) map[string]error
}

// ProjectionParent 投影父类
type ProjectionParent struct{}

// 实现接口方法: 投影执行入口
func (pp *ProjectionParent) Project(current Projection, entity model.Entity) map[string]error {
	// 执行结果 map
	returning := make(map[string]error)
	// 防御1：检查 current 是否为 nil 接口或空指针
	if current == nil || reflect.ValueOf(current).IsNil() {
		returning["error"] = fmt.Errorf("current projection is nil")
		return returning
	}
	if entity == nil {
		returning["error"] = fmt.Errorf("entity is nil")
		return returning
	}

	eventType := reflect.TypeOf((*event.Event)(nil)).Elem()
	errorType := reflect.TypeOf((*error)(nil)).Elem()

	for _, currentEvent := range entity.GetEvents() {
		key := currentEvent.GetName()
		// 生成投影方法名称
		projectMethodName := fmt.Sprintf("Project%s", key)
		// 反射调用投影方法
		callbackCall := reflect.ValueOf(current).MethodByName(projectMethodName)
		if !callbackCall.IsValid() {
			continue
		}

		// 防御2：检查方法签名 func(event.Event) error
		methodType := callbackCall.Type()
		if methodType.NumIn() != 1 || methodType.NumOut() != 1 ||
			!methodType.In(0).Implements(eventType) ||
			!methodType.Out(0).Implements(errorType) {
			returning[key] = fmt.Errorf("method %s has invalid signature", projectMethodName)
			continue
		}

		// 调用投影方法
		result := callbackCall.Call([]reflect.Value{reflect.ValueOf(currentEvent)})
		if err, ok := result[0].Interface().(error); ok && err != nil {
			returning[key] = err
			continue
		}
		returning[key] = nil
	}

	return returning
}
