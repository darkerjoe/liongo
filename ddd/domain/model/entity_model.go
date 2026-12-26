// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: EntityModel 领域实体模型接口
// +----------------------------------------------------------------------
package model

import "database/sql"

type EntityModel interface {
	// ScanRow 扫描单行
	// 返回实体, 当发生错误时, Entity 为 nil
	ScanRow(row *sql.Row) (Entity, error)
	// ScanRows 扫描多行
	// 返回实体切片, 当发生错误时, []Entity 为 nil
	ScanRows(rows *sql.Rows) ([]Entity, error)
	// TableName 返回实体对应的表名
	TableName() string
	// BuildEntity 生成实体对象
	BuildEntity() Entity
}
