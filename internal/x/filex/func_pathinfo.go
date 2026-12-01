// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncPathinfo 模拟PHP语言的pathinfo函数
// +----------------------------------------------------------------------
package filex

import (
	"path/filepath"
	"strings"
)

// example: ----------
//
//	    testPath := "http://pan.example.org:8080/index.php?a=1&a=2&b=&=3&&&&#fragment.html"
//	    fmt.Println(Pathinfo(testPath))
//	    ----- output -----
//	    dirname  : .\http:\pan.example.org:8080               // 目录路径
//	    basename : index.php?a=1&a=2&b=&=3&&&&#fragment.html  // 完整的文件名（含扩展名）
//		   extension: .html                                      // 文件的扩展名（包含点号）
//	    filename : index.php?a=1&a=2&b=&=3&&&&#fragment       // 文件主名（不含扩展名）
//	    ----- output -----
//
// example: ----------
func FuncPathinfo(path string) (dirname, basename, extension, filename string) {
	dir := filepath.Dir(path)             // 获取路径中的目录部分
	base := filepath.Base(path)           // 获取路径中的文件名部分
	ext := filepath.Ext(base)             // 获取文件的扩展名（包含点号）
	name := strings.TrimSuffix(base, ext) // 从文件名中去除扩展名，得到文件主名

	return dir, base, ext, name
}
