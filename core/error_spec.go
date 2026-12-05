// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 错误码/消息键目录
// +----------------------------------------------------------------------
package core

// 框架内置错误消息键。
const (
	ErrKeyBadRequest   = "error.bad_request"
	ErrKeyUnauthorized = "error.unauthorized"
	ErrKeyForbidden    = "error.forbidden"
	ErrKeyNotFound     = "error.not_found"
	ErrKeyConflict     = "error.conflict"
	ErrKeyInternal     = "error.internal"
	ErrKeyRequestNil   = "error.request.nil"
	ErrKeyServiceNF    = "error.service.not_found"
	ErrKeyBindTarget   = "error.bind.target"
	ErrKeyBindField    = "error.bind.field"
)

// ErrorSpec 错误码的静态定义。
type ErrorSpec struct {
	Code           int
	HTTPStatus     int
	Key            string
	DefaultMessage string
}

var (
	// ErrSpecBadRequest 参数错误
	ErrSpecBadRequest = ErrorSpec{40000, 400, ErrKeyBadRequest, "bad request"}
	// ErrSpecUnauthorized 未认证
	ErrSpecUnauthorized = ErrorSpec{40100, 401, ErrKeyUnauthorized, "unauthorized"}
	// ErrSpecForbidden 无权限
	ErrSpecForbidden = ErrorSpec{40300, 403, ErrKeyForbidden, "forbidden"}
	// ErrSpecNotFound 资源不存在
	ErrSpecNotFound = ErrorSpec{40400, 404, ErrKeyNotFound, "not found"}
	// ErrSpecConflict 冲突
	ErrSpecConflict = ErrorSpec{40900, 409, ErrKeyConflict, "conflict"}
	// ErrSpecInternal 内部错误
	ErrSpecInternal = ErrorSpec{50000, 500, ErrKeyInternal, "internal server error"}
	// ErrSpecRequestNil 请求为空
	ErrSpecRequestNil = ErrorSpec{40000, 400, ErrKeyRequestNil, "invalid request"}
	// ErrSpecServiceNotFound 用例服务不存在
	ErrSpecServiceNotFound = ErrorSpec{40400, 404, ErrKeyServiceNF, "service not found"}
	// ErrSpecBindTarget 绑定目标非法
	ErrSpecBindTarget = ErrorSpec{40000, 400, ErrKeyBindTarget, "invalid bind target"}
	// ErrSpecBindField 字段绑定失败
	ErrSpecBindField = ErrorSpec{40000, 400, ErrKeyBindField, "invalid field value"}
)

var errorDefaults = map[string]string{
	ErrKeyBadRequest:   ErrSpecBadRequest.DefaultMessage,
	ErrKeyUnauthorized: ErrSpecUnauthorized.DefaultMessage,
	ErrKeyForbidden:    ErrSpecForbidden.DefaultMessage,
	ErrKeyNotFound:     ErrSpecNotFound.DefaultMessage,
	ErrKeyConflict:     ErrSpecConflict.DefaultMessage,
	ErrKeyInternal:     ErrSpecInternal.DefaultMessage,
	ErrKeyRequestNil:   ErrSpecRequestNil.DefaultMessage,
	ErrKeyServiceNF:    ErrSpecServiceNotFound.DefaultMessage,
	ErrKeyBindTarget:   ErrSpecBindTarget.DefaultMessage,
	ErrKeyBindField:    ErrSpecBindField.DefaultMessage,
}

// ErrorDefaultMessage 返回消息键对应的默认英文文案。
func ErrorDefaultMessage(key string) string {
	return errorDefaults[key]
}

// NewAppErrorSpec 按错误码定义创建错误。
func NewAppErrorSpec(spec ErrorSpec, args ...any) *AppError {
	return &AppError{
		Code:       spec.Code,
		HTTPStatus: spec.HTTPStatus,
		Key:        spec.Key,
		Args:       args,
		Message:    spec.DefaultMessage,
	}
}

// WrapAppErrorSpec 按错误码定义包装底层错误。
func WrapAppErrorSpec(cause error, spec ErrorSpec, args ...any) *AppError {
	err := NewAppErrorSpec(spec, args...)
	err.Cause = cause
	return err
}
