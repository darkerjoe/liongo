// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: TypeLoaderResult 加载器结果结构体
// +----------------------------------------------------------------------
package filex

type TypeLoadResult struct {
	Name string // 文件名, 不含后缀, 如 "app"
	Type string // 文件类型, 不含 "." 号, 如 "json"
	Data []byte // 文件内容 byte slice
}
