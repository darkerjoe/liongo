package infra

import (
	"time"
)

// TaskRow ddd_tasks 持久化行模型
type TaskRow struct {
	Id        string    `db:"id" pk:"true"`
	Title     string    `db:"title"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at" created:"true"`
	UpdatedAt time.Time `db:"updated_at" updated:"true"`
}

// TableName 返回表名
func (TaskRow) TableName() string { return "ddd_tasks" }
