// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Liongo 门面包入口
// +----------------------------------------------------------------------
//
// Package liongo 是框架对外的唯一入口。
//
// 它做三件事:
//  1. 聚合注入: blank import 全部内置驱动, 导入本包即完成注册;
//  2. 可用性: 外部 module 只需 import 本包, 无需触碰 internal/**;
//  3. 稳定 API 面: 转发 8 个 New* 函数, 并导出使用方必需的内部类型
//     (查询条件、DB 配置、日志等级)。
//
// 使用方式:
//
//	import (
//	    liongo "github.com/darkerjoe/liongo/v8"
//	)
//
//	cache, err := liongo.NewCache("smap", nil)
package liongo
