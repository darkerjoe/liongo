// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncWriteAny 将任意类型的数据写入 io.Writer 接口实例.
// +----------------------------------------------------------------------
package assertx

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"time"
)

// FuncWriteAny 将任意类型的数据写入 io.Writer 接口实例.
// 对于 HTTP 响应, 比如输出 JSON 时, 需设置 Content-Type: application/json 头信息.
// 支持的类型：
//   - nil: 写入 "null"
//   - string, []byte: 直接写入
//   - 所有整数/浮点/复数/布尔: 使用 fmt.Fprint 写入（保持原样）
//   - error: 写入 error.Error()
//   - time.Time: 写入 RFC3339 格式字符串
//   - io.Reader: 流式拷贝到 w（不关闭 reader）
//   - 其他类型: 通过 json.Marshal 或 json.Encoder 写入（自动处理结构体、map、切片等）
//
// 注意：对于 io.Reader, 如果需要重复使用, 调用者需保证读取后重置.
func FuncWriteAny(w io.Writer, data any) error {
	// 处理 nil
	if data == nil {
		_, err := w.Write([]byte("null"))
		return err
	}
	// io.Reader / error must be matched before pointer dereferencing:
	// their interfaces are commonly implemented on pointer receivers.
	switch x := data.(type) {
	case io.Reader:
		_, err := io.Copy(w, x)
		return err
	case error:
		_, err := w.Write([]byte(x.Error()))
		return err
	}
	// 通过反射获取值的类型和种类，用于分类处理
	v := reflect.ValueOf(data)
	// 对于指针，解引用到实际值（但小心 nil 指针）
	// 使用 reflect.Ptr 会提示优化: Constant reflect.Ptr should be inlined
	// 在 reflect 包中，Ptr 是 Pointer 的一个已弃用（deprecated）的别名, 因此应该使用 Point 而不是 Ptr
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			_, err := w.Write([]byte("null"))
			return err
		}
		v = v.Elem()
		// 重新赋值 data 为解引用后的值，便于后续 switch
		data = v.Interface()
	}
	// 再次检查 nil（解引用后可能变成零值但非 nil interface）
	if data == nil {
		_, err := w.Write([]byte("null"))
		return err
	}

	// 基于类型 switch（部分类型需要特殊处理）
	switch x := data.(type) {
	case string:
		_, err := w.Write([]byte(x))
		return err
	case []byte:
		_, err := w.Write(x)
		return err
	case time.Time:
		_, err := w.Write([]byte(x.Format(time.RFC3339)))
		return err
	case bool, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, complex64, complex128:
		// 基础数值和布尔类型使用 fmt.Fprint 直接转换
		_, err := fmt.Fprint(w, x)
		return err
	default:
		// 对于其他复杂类型（结构体、map、切片、数组等），使用 JSON 编码
		// 为减少内存分配，使用 json.Encoder 直接写入 w
		enc := json.NewEncoder(w)
		return enc.Encode(x)
	}
}
