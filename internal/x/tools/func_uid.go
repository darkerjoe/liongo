// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: BuildUid|CheckUid 创建与验证 uid 助手函数
// +----------------------------------------------------------------------
package tools

import "github.com/google/uuid"

// BuildUid 创建Uid
func BuildUid(version int) (string, error) {
	var uid uuid.UUID
	var err error
	switch version {
	case 6:
		uid, err = uuid.NewV6()
	case 7:
		uid, err = uuid.NewV7()
	default:
		uid, err = uuid.NewRandom()
	}
	if err != nil {
		return "", err
	}
	return uid.String(), err
}

// FuncCheckUid 验证Uid
func CheckUid(uid string) error {
	if err := uuid.Validate(uid); err != nil {
		return err
	}
	return nil
}
