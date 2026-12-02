package infra

import (
	"log"

	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
)

// NewPublisher 创建任务事件发布器
func NewPublisher() *dddmodel.PublisherBase {
	return &dddmodel.PublisherBase{
		Routes: []dddmodel.PublisherRoute{
			{
				Event:      domain.NewTaskWasCreated("", ""),
				Subscriber: []dddmodel.Subscriber{NewTaskCreatedLogger()},
			},
			{
				Event:      domain.NewTaskWasUpdated("", "", ""),
				Subscriber: []dddmodel.Subscriber{NewTaskCreatedLogger()},
			},
			{
				Event:      domain.NewTaskWasDeleted(""),
				Subscriber: []dddmodel.Subscriber{NewTaskCreatedLogger()},
			},
		},
	}
}

// TaskCreatedLogger 任务创建日志订阅者
type TaskCreatedLogger struct {
	dddmodel.SubscriberBase
}

// NewTaskCreatedLogger 创建订阅者
func NewTaskCreatedLogger() *TaskCreatedLogger {
	return &TaskCreatedLogger{SubscriberBase: dddmodel.SubscriberBase{
		Name: "TaskCreatedLogger",
		Desc: "log task created event",
	}}
}

var _ dddmodel.Subscriber = (*TaskCreatedLogger)(nil)

// Handler 处理任务事件
func (s *TaskCreatedLogger) Handler(current event.Event) error {
	switch item := current.(type) {
	case *domain.TaskWasCreated:
		log.Printf("event: %s id=%s title=%q", item.GetName(), item.TaskId, item.Title)
	case *domain.TaskWasUpdated:
		log.Printf("event: %s id=%s title=%q status=%q", item.GetName(), item.TaskId, item.Title, item.Status)
	case *domain.TaskWasDeleted:
		log.Printf("event: %s id=%s", item.GetName(), item.TaskId)
	default:
		log.Printf("event: %s", current.GetName())
	}
	return nil
}
