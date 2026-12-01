// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Response DTO响应接口
// +----------------------------------------------------------------------
package infra

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Request DTO 子类接口
type ResponseAbstract interface {
	ParseCallback() error
}
type Response interface {
	// 注册子类
	RegisterAbstract(child ResponseAbstract)
	// 解析结果到结构字段
	ParseResult(result any) error
	// 单条响应数据写入
	Data(data map[string]any)
	// 多条响应数据写入
	Datas(datas []map[string]any)
	// 结果返回
	// 无论是否出错都会返回一个完整的 map 数据
	// code/info/status 在错误时有特殊表示
	Render() map[string]any
	// 分页输出
	// @param  offset int 起始位置
	// @param  limit  int 每页数量
	// @return *VIO
	Paging(offset int, limit int) Response
	// 异常数据写入
	// @return *VIO
	Excepts(errs []error)
	// 设置字段别名
	// @param  alias map[string]string 别名定义 map 映射, key为原名, value为别名
	// @return *VIO
	SetAlias(alias map[string]string) Response
	// 返回字段别名定义
	// @return map[string]string
	GetAlias() map[string]string
	// 设置过滤字段
	// @param  item string 过滤字段列表, 多个字段用","号分隔
	// @return *IViewObject
	SetFilterField(item string) Response
	// 返回过滤字段定义
	// @return []string
	GetFilterField() []string
	// 字段别名转换
	// @param  response map[string]any
	// @return map[string]any
	WithAlias(item map[string]any) map[string]any
	// 处理筛选字段
	// @param  response map[string]any
	// @return map[string]any
	WithFilter(item map[string]any) map[string]any
}

// ResponseFactory 出参数据对象基础设施工厂类
type ResponseFactory struct {
	child   ResponseAbstract
	Code    int               // 返回状态码, 同 HTTP 状态码
	Info    string            // 返回信息, success|error
	OneData map[string]any    // 单条查询响应数据
	MulData []map[string]any  // 多条查询响应数据
	Count   int               // 返回数据统计
	Status  int               // 返回状态, 0=数据非法 1=数据正常
	Page    map[string]int    // 返回分页信息, map[string]int{"status": 1, "total": 100, "current": 2}
	Alias   map[string]string // 字段别名, key 为原名, value 为别名
	Filter  []string          // 筛选字段

	lawData map[string]any // 结果字段

	isMuli   bool // 标记是否多条, 多条返回 []map[string]any
	isData   bool // 标记是否已写入过内容
	isRender bool // 标记是否已输出过内容
}

// 架构函数
func NewResponseFactory() *ResponseFactory {
	ins := &ResponseFactory{}
	ins.Initialize()
	return ins
}

// 初始化字段
func (rf *ResponseFactory) Initialize() {
	rf.Code = 200
	rf.Info = "success"
	rf.Count = 1
	rf.Status = 1
	rf.Page = map[string]int{"status": 0, "total": 0, "current": 0}

	rf.isMuli = false
	rf.isData = false
	rf.isRender = false

	rf.lawData = make(map[string]any)
	rf.OneData = make(map[string]any)
	rf.MulData = make([]map[string]any, 0)
}

// 实现接口方法: 注册子类
func (rf *ResponseFactory) RegisterAbstract(child ResponseAbstract) {
	rf.child = child
}

// 实现接口方法: 解析结果到结构字段
func (rf *ResponseFactory) ParseResult(result any) error {
	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(jsonBytes, &rf.child); err != nil {
		return err
	}
	return rf.child.ParseCallback()
}

// 实现接口方法: 结果返回
func (fr *ResponseFactory) Render() map[string]any {
	if fr.isRender { // @todo: 后续需要考虑这个是否合理
		return nil
	}
	// 处理数据
	switch fr.isMuli {
	case true:
		// 先筛选再转别名
		if len(fr.Filter) != 0 {
			for idx, item := range fr.MulData {
				fr.MulData[idx] = fr.WithFilter(item)
			}
		}
		if len(fr.Alias) != 0 {
			for idx, item := range fr.MulData {
				fr.MulData[idx] = fr.WithAlias(item)
			}
		}
		fr.lawData["data"] = fr.MulData
	default:
		// 先筛选再转别名
		if len(fr.Filter) != 0 {
			fr.OneData = fr.WithFilter(fr.OneData)
		}
		if len(fr.Alias) != 0 {
			fr.OneData = fr.WithAlias(fr.OneData)
		}
		fr.lawData["data"] = fr.OneData
	}

	fr.lawData["code"] = fr.Code
	fr.lawData["info"] = fr.Info
	fr.lawData["page"] = fr.Page
	fr.lawData["count"] = fr.Count
	fr.lawData["status"] = fr.Status

	// 标记输出状态
	fr.isRender = true

	return fr.lawData
}

// 实现接口方法: 单条响应数据写入
func (fr *ResponseFactory) Data(data map[string]any) {
	maps.Copy(fr.OneData, data)
	fr.isMuli = false
}

// 实现接口方法: 多条响应数据写入
func (fr *ResponseFactory) Datas(datas []map[string]any) {
	fr.MulData = append(fr.MulData, datas...)
	fr.isMuli = true
}

// 实现接口方法: 异常返回
func (fr *ResponseFactory) Excepts(errs []error) {
	// 构造返回数据
	fr.Code = 500
	fr.Info = "error"
	fr.Page = map[string]int{"status": 0, "total": 0, "current": 0}
	fr.Status = 0
	// 清空已有的返回数据
	fr.MulData = fr.MulData[:0]
	for index, err := range errs {
		key := "error-" + strconv.Itoa(index)
		fr.MulData = append(fr.MulData, map[string]any{key: err.Error()})
	}
	// 统计错误条数
	fr.Count = len(fr.MulData)

	fr.isMuli = true
}

// 实现接口方法: 分页输出
func (fr *ResponseFactory) Paging(offset, limit int) Response {
	// 无法分页直接返回
	if len(fr.MulData) < 1 || len(fr.MulData) < limit {
		return fr
	}
	currentPage := offset                                             // 当前页
	totalPage := math.Ceil(float64(len(fr.MulData)) / float64(limit)) // 总页数
	prefixIndex := (offset - 1) * limit                               // 起始位置
	suffixIndex := prefixIndex + limit                                // 结束位置
	// 处理边界情况
	if currentPage > int(totalPage) {
		currentPage = int(totalPage)
	}
	fr.MulData = fr.MulData[prefixIndex:suffixIndex]

	fr.Page["status"] = 1
	fr.Page["total"] = int(totalPage)
	fr.Page["current"] = currentPage

	return fr
}

// 实现接口方法: 设置字段别名
func (fr *ResponseFactory) SetAlias(alias map[string]string) Response {
	fr.Alias = alias
	return fr
}

// 实现接口方法: 返回字段别名定义
func (fr *ResponseFactory) GetAlias() map[string]string {
	return fr.Alias
}

// 实现接口方法: 设置过滤字段
func (fr *ResponseFactory) SetFilterField(item string) Response {
	if item == "" {
		return fr
	}
	if strings.Contains(item, ",") {
		for splitItem := range strings.SplitSeq(item, ",") {
			fr.Filter = append(fr.Filter, strings.TrimSpace(splitItem))
		}
	} else {
		fr.Filter = append(fr.Filter, item)
	}
	return fr
}

// 实现接口方法: 返回过滤字段定义
func (fr *ResponseFactory) GetFilterField() []string {
	return fr.Filter
}

// 实现接口方法: 字段别名转换
func (fr *ResponseFactory) WithAlias(item map[string]any) map[string]any {
	newMap := make(map[string]any)

	for key, val := range item {
		if _, exist := fr.Alias[key]; !exist {
			newMap[key] = val // 无需替换, 保持原样
		}
		newMap[fr.Alias[key]] = val // 替换成新值
	}

	return newMap
}

// 实现接口方法: 处理筛选字段
func (fr *ResponseFactory) WithFilter(item map[string]any) map[string]any {
	newMap := make(map[string]any)

	for key, val := range item {
		if slices.Contains(fr.Filter, key) {
			newMap[key] = val
		}
	}

	return newMap
}
