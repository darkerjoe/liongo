// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: ORM 模型基类与标签约定
// +----------------------------------------------------------------------

package orm

import "time"

// Model 通用模型基类, 可嵌入业务结构体
//
// 标签约定:
//
//	db:"column"   数据库列名, 必填; db:"-" 表示忽略
//	pk:"true"     主键
//	auto:"true"   自增主键
//	created:"true" 创建时间, 插入时自动填充
//	updated:"true" 更新时间, 插入/更新时自动填充
//
// 主键目前支持数值类型(int/uint)与字符串; 自增主键仅数值类型.
type Model struct {
	Id        int64     `db:"id" pk:"true" auto:"true"`
	CreatedAt time.Time `db:"created_at" created:"true"`
	UpdatedAt time.Time `db:"updated_at" updated:"true"`
}
