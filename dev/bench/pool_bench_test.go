// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：pool_bench_test.go
// +----------------------------------------------------------------------

package bench

import (
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func BenchmarkPoolParallelFind(b *testing.B) {
	for _, target := range targets() {
		b.Run(target.name, func(b *testing.B) {
			db := target.open(b)
			defer db.Close()
			db.DB().SetMaxOpenConns(8)
			db.DB().SetMaxIdleConns(4)
			_, _ = db.DB().Exec("DROP TABLE IF EXISTS bench_tasks")
			if _, err := db.DB().Exec(target.ddl); err != nil {
				b.Fatal(err)
			}
			defer db.DB().Exec("DROP TABLE IF EXISTS bench_tasks")
			result, err := db.Table("bench_tasks").Insert(map[string]any{
				"tenant_id": "t1", "title": "pool", "status": "todo",
			})
			if err != nil {
				b.Fatal(err)
			}
			id, err := result.LastInsertId()
			if err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				local := db
				if cloner, ok := db.(interface{ Clone() core.Db }); ok {
					local = cloner.Clone()
				}
				for pb.Next() {
					row, err := local.Table("bench_tasks").Field("id,title").Where(map[string]any{"id": id}).Find()
					if err != nil {
						b.Fatal(err)
					}
					var gotID int64
					var title string
					if err := row.Scan(&gotID, &title); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
