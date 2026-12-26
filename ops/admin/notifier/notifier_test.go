// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Notifier admin component tests
// +----------------------------------------------------------------------
package notifier

import (
	"testing"

	"github.com/darkerjoe/liongo/ops/admin"
)

func TestRegisterNotifier(t *testing.T) {
	registry := admin.NewRegistry()
	err := Register(registry, Options{Name: "mail", Stats: func() Snapshot {
		return Snapshot{Enqueued: 10, Sent: 9, Pending: 1}
	}})
	if err != nil {
		t.Fatal(err)
	}
}
