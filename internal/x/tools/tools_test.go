// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: tools tests
// +----------------------------------------------------------------------
package tools

import "testing"

func TestUIDHelpers(t *testing.T) {
	for _, version := range []int{4, 6, 7} {
		uid, err := BuildUid(version)
		if err != nil {
			t.Fatalf("BuildUid(%d): %v", version, err)
		}
		if err := CheckUid(uid); err != nil {
			t.Fatalf("CheckUid(%q): %v", uid, err)
		}
	}
	if err := CheckUid("not-a-uid"); err == nil {
		t.Fatal("invalid UID should fail")
	}
}
