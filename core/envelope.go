// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 统一响应信封
// +----------------------------------------------------------------------
package core

// Envelope 统一响应信封。
// 所有框架生成的 JSON 响应（app / ddd / mvc）都应使用该结构。
type Envelope struct {
	Code    int       `json:"code"`
	Message string    `json:"message"`
	Data    any       `json:"data"`
	Meta    *PageMeta `json:"meta,omitempty"`
	TraceID string    `json:"trace_id,omitempty"`
}

// PageMeta 分页元信息。
type PageMeta struct {
	Page  int   `json:"page"`
	Size  int   `json:"size"`
	Total int64 `json:"total"`
	Pages int   `json:"pages"`
}

// PageData 分页数据；MVC JSON 视图会拆成 data + meta。
type PageData struct {
	Items any
	Meta  *PageMeta
}

// NewPageData 创建分页数据。
func NewPageData(items any, total int64, page, size int) PageData {
	return PageData{Items: items, Meta: NewPageMeta(total, page, size)}
}

// NewPageMeta 创建分页元信息；page/size 非法时回退到 1/20。
func NewPageMeta(total int64, page, size int) *PageMeta {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	pages := 0
	if total > 0 {
		pages = int((total + int64(size) - 1) / int64(size))
	}
	return &PageMeta{Page: page, Size: size, Total: total, Pages: pages}
}
