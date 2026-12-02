package domain

import "time"

// TaskWasCreated 任务创建事件
type TaskWasCreated struct {
	TaskId     string
	Title      string
	OccurredOn time.Time
}

// NewTaskWasCreated 创建事件
func NewTaskWasCreated(taskId, title string) *TaskWasCreated {
	return &TaskWasCreated{
		TaskId:     taskId,
		Title:      title,
		OccurredOn: time.Now().UTC(),
	}
}

// GetName 返回事件名, 必须与结构体名一致
func (e *TaskWasCreated) GetName() string { return "TaskWasCreated" }

// GetDesc 返回事件说明
func (e *TaskWasCreated) GetDesc() string { return "task was created" }

// GetAttr 返回事件持有的实体数据
func (e *TaskWasCreated) GetAttr() any { return e }

// GetOccurredOn 返回发生时间
func (e *TaskWasCreated) GetOccurredOn() time.Time { return e.OccurredOn }
