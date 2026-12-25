// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL event stream error classification
// +----------------------------------------------------------------------
package eventstore

import (
	"fmt"
	"strings"
)

func classifyWriteError(stream string, streamVersion int64, err error) error {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "duplicate") || strings.Contains(message, "unique constraint") || strings.Contains(message, "unique key") {
		if strings.Contains(message, "event_id") {
			return fmt.Errorf("%w: %v", ErrDuplicateEvent, err)
		}
		return fmt.Errorf("%w: stream %q version %d: %v", ErrVersionConflict, stream, streamVersion, err)
	}
	return fmt.Errorf("eventstore: append event: %w", err)
}
