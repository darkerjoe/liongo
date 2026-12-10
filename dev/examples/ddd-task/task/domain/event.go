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

// TaskWasUpdated 任务更新事件
type TaskWasUpdated struct {
	TaskId     string
	Title      string
	Status     string
	OccurredOn time.Time
}

// NewTaskWasUpdated 创建更新事件
func NewTaskWasUpdated(taskId, title, status string) *TaskWasUpdated {
	return &TaskWasUpdated{
		TaskId:     taskId,
		Title:      title,
		Status:     status,
		OccurredOn: time.Now().UTC(),
	}
}

// GetName 返回事件名
func (e *TaskWasUpdated) GetName() string { return "TaskWasUpdated" }

// GetDesc 返回事件说明
func (e *TaskWasUpdated) GetDesc() string { return "task was updated" }

// GetAttr 返回事件持有的实体数据
func (e *TaskWasUpdated) GetAttr() any { return e }

// GetOccurredOn 返回发生时间
func (e *TaskWasUpdated) GetOccurredOn() time.Time { return e.OccurredOn }

// TaskWasDeleted 任务删除事件
type TaskWasDeleted struct {
	TaskId     string
	OccurredOn time.Time
}

// NewTaskWasDeleted 创建删除事件
func NewTaskWasDeleted(taskId string) *TaskWasDeleted {
	return &TaskWasDeleted{TaskId: taskId, OccurredOn: time.Now().UTC()}
}

// GetName 返回事件名
func (e *TaskWasDeleted) GetName() string { return "TaskWasDeleted" }

// GetDesc 返回事件说明
func (e *TaskWasDeleted) GetDesc() string { return "task was deleted" }

// GetAttr 返回事件持有的实体数据
func (e *TaskWasDeleted) GetAttr() any { return e }

// GetOccurredOn 返回发生时间
func (e *TaskWasDeleted) GetOccurredOn() time.Time { return e.OccurredOn }

// TaskWasRestored 任务恢复事件
type TaskWasRestored struct {
	TaskId     string
	OccurredOn time.Time
}

// NewTaskWasRestored 创建恢复事件
func NewTaskWasRestored(taskId string) *TaskWasRestored {
	return &TaskWasRestored{TaskId: taskId, OccurredOn: time.Now().UTC()}
}

// GetName 返回事件名
func (e *TaskWasRestored) GetName() string { return "TaskWasRestored" }

// GetDesc 返回事件说明
func (e *TaskWasRestored) GetDesc() string { return "task was restored" }

// GetAttr 返回事件持有的实体数据
func (e *TaskWasRestored) GetAttr() any { return e }

// GetOccurredOn 返回发生时间
func (e *TaskWasRestored) GetOccurredOn() time.Time { return e.OccurredOn }
