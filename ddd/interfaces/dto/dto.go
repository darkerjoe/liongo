// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Transport DTO aliases
// +----------------------------------------------------------------------
package dto

import appdto "github.com/darkerjoe/liongo/ddd/application/dto"

// The transport layer may reuse the application pagination/result shape.
type IDRequest = appdto.IDRequest
type PageRequest = appdto.PageRequest
type PageResult[T any] = appdto.PageResult[T]
type BatchError = appdto.BatchError
type BatchResult = appdto.BatchResult
