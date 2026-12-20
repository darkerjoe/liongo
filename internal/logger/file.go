// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: File 文件日志驱动实现类
// +----------------------------------------------------------------------
package logger

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

type File struct {
	base
	opts *fileOpts

	mu            sync.Mutex // 保护文件句柄与写入(独立于 base.mu, 避免重入)
	rootDir       string     // 根目录
	fileExt       string     // 文件后缀名
	maxSize       int64      // 允许单个日志文件最大内容(bytes)
	maxFile       int        // 单个目录最大日志文件数量
	RealtimeWrite bool       // 是否实时写入
	curSize       int64      // 文件当前大小(bytes)
	curFile       *os.File   // 当前文件对象
}

// 架构函数
// opts internal.Opts 日志配置
func NewFile(ctx context.Context, config map[string]any) *File {
	// 先分配配置对象, 避免把 nil 指针传给 Map2Struct
	ins := &File{opts: &fileOpts{}}
	// 默认配置
	var err error
	rawOpts := defaultFileOpts
	if config != nil && len(config) != 0 {
		rawOpts, err = maps.DeepMerge(rawOpts, config)
		if err != nil {
			panic(fmt.Errorf("Logger.File error, merge configuration failed: %w", err))
		}
	}
	// 配置项转配置结构体
	if err := maps.Map2Struct(rawOpts, ins.opts); err != nil {
		panic(fmt.Errorf("Logger.File error, configuration conversion failed: %w", err))
	}
	ins.opts.Ctx = ctx
	ins.maxSize = int64(ins.opts.MaxSize) * 1024 * 1024

	// 检查并创建目录
	if err := os.MkdirAll(ins.opts.LogPath, 0755); err != nil {
		panic(fmt.Errorf("Logger.File error, failed to create log directory: %w", err))
	}

	// 注册子类
	ins.subclass = subclass{
		abWrite: ins.AbWrite,
		flush:   ins.Flush,
	}
	// 初始化 logger
	ins.Initialize(ins.opts)
	// 启动定时刷新
	ins.startTicker()

	return ins
}

// 实现 LogChildAbstract 接口方法: 写入文件
func (f *File) AbWrite(rb bytes.Buffer) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	// 检查文件日期是否需要轮转
	if err := f.todayRotate(); err != nil {
		return err
	}
	// 检查文件大小是否需要轮转
	if err := f.sizeRotate(int64(rb.Len())); err != nil {
		return err
	}
	// 写入文件
	n, err := f.curFile.Write(rb.Bytes())
	// 更新文件大小
	f.curSize += int64(n)
	return err
}

// 实现接口方法: 日志内容写入文件
func (f *File) Write() error {
	return f.Flush()
}

// 实现接口方法: 冲刷缓存数据
// 先把缓冲区交给 AbWrite 落盘, 再执行 fsync
func (f *File) Flush() error {
	if err := f.base.Flush(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.curFile == nil {
		return nil
	}
	return f.curFile.Sync() // 强制将操作系统中的内容写入文件, 防断电丢日志
}

// 实现接口方法: 关闭文件流
func (f *File) Close() error {
	// 先停定时器(不持锁), 避免与刷新协程互相等待
	f.stopTicker()
	if err := f.Flush(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.curFile != nil {
		err := f.curFile.Close()
		f.curFile = nil
		return err
	}
	return nil
}

// ---------- helper method: private
// 取得新文件名称
// 新文件名称的格式为: rootpath/2026-06-09.log
// 以当天日期为文件名称, 也是判断是否需要新建文件的依据
func (f *File) buildFileName(t time.Time) string {
	return filepath.Join(f.opts.LogPath, t.Format("2006-01-02")+f.opts.FileExt)
}

// 当前备份名称方法
func (f *File) buildBakName(t time.Time) string {
	// 以更细的时间戳作为备份名
	timestamp := t.Format("20060102-150405")
	backupName := f.curFile.Name() + "." + timestamp
	return backupName
}

// 按日期检查是否需要切换文件
// 赋值 CurFile|Curdail|CurSize
func (f *File) todayRotate() error {
	name := f.buildFileName(time.Now())
	if f.curFile == nil || f.curFile.Name() != name {
		if f.curFile != nil {
			_ = f.curFile.Close()
			f.curFile = nil
		}
		if err := f.openFile(name); err != nil {
			return err
		}
	}
	return nil
}

// 按大小检查是否需要切换文件
// 文件超出最大限定值时进行轮转, batchSize 为本次待写入字节数
func (f *File) sizeRotate(batchSize int64) error {
	if f.maxSize <= 0 {
		return nil
	}
	if f.curSize+batchSize < f.maxSize {
		return nil
	}
	if f.curFile == nil {
		return f.openFile(f.buildFileName(time.Now()))
	}
	oldName := f.curFile.Name()
	_ = f.curFile.Close()
	f.curFile = nil

	// 先把旧文件改名; 失败则恢复原名继续写, 避免 logger 永久失效
	if err := os.Rename(oldName, f.buildBakName(time.Now())); err != nil {
		_ = f.openFile(oldName)
		return err
	}
	// 再打开新文件; 失败时 curFile 保持 nil, 下次调用会重试
	return f.openFile(f.buildFileName(time.Now()))
}

// 打开文件
// 赋值 CurFile|CurSize|CurDail
func (f *File) openFile(filepath string) error {
	fileObj, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	info, err := fileObj.Stat()
	if err != nil {
		fileObj.Close()
		return err
	}
	f.curFile = fileObj     // 更新文件对象
	f.curSize = info.Size() // 更新文件大小
	return nil
}
