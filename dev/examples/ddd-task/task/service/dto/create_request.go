package dto

import (
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
)

// CreateRequest 创建任务请求
type CreateRequest struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

// Parse 把入口参数解析到 DTO
func (r *CreateRequest) Parse(params map[string]any) error {
	if err := parseParams(params, r); err != nil {
		return err
	}
	r.Title = strings.TrimSpace(r.Title)
	if r.Status == "" {
		r.Status = "todo"
	}
	return nil
}

// Validate 字段校验
func (r *CreateRequest) Validate() map[string][]string {
	errs := make(map[string][]string)
	if r.Title == "" {
		errs["title"] = append(errs["title"], "title is required")
	}
	if len(r.Title) > 128 {
		errs["title"] = append(errs["title"], "title is too long")
	}
	if !domain.ValidStatus(r.Status) {
		errs["status"] = append(errs["status"], "status must be todo, doing or done")
	}
	return errs
}

// ErrMessage 把校验错误转成可展示消息
func ErrMessage(errs map[string][]string) error {
	if len(errs) == 0 {
		return nil
	}
	parts := make([]string, 0, len(errs))
	for field, messages := range errs {
		parts = append(parts, field+": "+strings.Join(messages, ", "))
	}
	return fmt.Errorf("%s", strings.Join(parts, "; "))
}
