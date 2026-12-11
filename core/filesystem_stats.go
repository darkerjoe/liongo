// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/filesystem_stats.go
// +----------------------------------------------------------------------

package core

// FileSystemStats 是文件系统驱动的进程内累计统计。
type FileSystemStats struct {
	Opens        uint64
	Reads        uint64
	Writes       uint64
	Removes      uint64
	Lists        uint64
	Stats        uint64
	Errors       uint64
	BytesRead    int64
	BytesWritten int64
}

// FileSystemStatsProvider 可选：驱动提供累计统计。
type FileSystemStatsProvider interface {
	FileSystemStats() FileSystemStats
}

// FileSystemDurationProvider 可选：驱动提供自上次抓取以来的操作耗时样本。
type FileSystemDurationProvider interface {
	DrainFileSystemDurations() map[string][]float64
}
