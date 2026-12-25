// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Optional latest-position contract for projection lag
// +----------------------------------------------------------------------
package eventstore

import "context"

// PositionStore exposes the latest global event position. Projectors use it to
// report lag without reading the whole stream.
type PositionStore interface {
	LatestPosition(ctx context.Context) (int64, error)
}
