// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FuncLoadDire|FuncLoadFile|FuncLoadParse 加载器助手函数
// +----------------------------------------------------------------------
package filex

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// FuncLoadDire 读取目录下全部文件
// @param. spSuffix string 获取指定后缀的文件
// @param. exSuffix string 排除指定后缀的文件
func FuncLoadDire(direpath string, spSuffix, exSuffix string) ([]TypeLoadResult, error) {
	if !FuncIsDir(direpath) {
		return nil, fmt.Errorf("parameter direpath=%s is not a legal directory", direpath)
	}
	// 读取目录文件
	files, err := os.ReadDir(direpath)
	if err != nil {
		return nil, fmt.Errorf("error reading directory %s is: %s", direpath, err.Error())
	}
	result := make([]TypeLoadResult, 0, len(files))
	for _, file := range files {
		// 生成完整的文件路径
		filepath := filepath.Join(direpath, file.Name())
		// 取得文件后缀名
		ext := FuncFileExt(filepath)
		if exSuffix != "" && ext == exSuffix {
			continue
		}
		if spSuffix != "" && ext != spSuffix {
			continue
		}
		lr, err := FuncLoadFile(filepath)
		if err != nil {
			continue
		}
		result = append(result, lr)
	}
	return result, nil
}

// FuncLoadFile 读取单个文件
func FuncLoadFile(filepath string) (TypeLoadResult, error) {
	if !FuncIsFile(filepath) || !FuncFileExists(filepath) {
		return TypeLoadResult{}, fmt.Errorf("parameter filepath=%s is not a legal file", filepath)
	}
	// 读取文件内容
	data, err := os.ReadFile(filepath)
	if err != nil {
		return TypeLoadResult{}, fmt.Errorf("error reading file %s is : %s", filepath, err.Error())
	}
	_, _, extension, filename := FuncPathinfo(filepath)

	return TypeLoadResult{Name: filename, Type: extension[1:], Data: data}, nil
}

// LoadParse 解析加载结果
func FuncLoadParse(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
