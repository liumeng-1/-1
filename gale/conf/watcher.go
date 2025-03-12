package conf

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

const (
	// WriteDelay 写入延迟时间
	WriteDelay = time.Millisecond * 100
	// DebounceTime 防抖动时间
	DebounceTime = time.Millisecond * 500
)

// FileWatcher 文件监听器
type FileWatcher[T any] struct {
	watcher    *fsnotify.Watcher
	watchMap   sync.Map // map[string]watchItem[T]
	loadFunc   func(string, T) error
	errorFunc  func(error) // 错误回调函数
	stopChan   chan struct{}
	lastEvents *sync.Map // 使用sync.Map替代普通map以保证并发安全
}

type watchItem[T any] struct {
	path   string
	target T
}

// NewFileWatcher 创建文件监听器
func NewFileWatcher[T any](loadFunc func(string, T) error) (*FileWatcher[T], error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("创建文件监听器失败: %w", err)
	}

	fw := &FileWatcher[T]{
		watcher:    w,
		loadFunc:   loadFunc,
		stopChan:   make(chan struct{}),
		lastEvents: &sync.Map{},
	}

	go fw.watchChanges()
	return fw, nil
}

// SetErrorCallback 设置错误回调函数
func (w *FileWatcher[T]) SetErrorCallback(errorFunc func(error)) {
	w.errorFunc = errorFunc
}

// handleError 处理错误
func (w *FileWatcher[T]) handleError(err error) {
	if w.errorFunc != nil {
		w.errorFunc(err)
	} else {
		fmt.Printf("文件监听错误: %v\n", err)
	}
}

// cleanupLastEvents 清理过期的lastEvents记录
func (w *FileWatcher[T]) cleanupLastEvents() {
	w.lastEvents.Range(func(key, value interface{}) bool {
		if lastTime, ok := value.(time.Time); ok {
			if time.Since(lastTime) > time.Minute*5 { // 5分钟后清理
				w.lastEvents.Delete(key)
			}
		}
		return true
	})
}

// watchChanges 监听文件变化
func (w *FileWatcher[T]) watchChanges() {
	ticker := time.NewTicker(time.Minute) // 每分钟清理一次过期记录
	defer ticker.Stop()

	for {
		select {
		case <-w.stopChan:
			return
		case <-ticker.C:
			w.cleanupLastEvents()
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			absPath, err := filepath.Abs(event.Name)
			if err != nil {
				w.handleError(fmt.Errorf("获取文件绝对路径失败: %w", err))
				continue
			}

			// 检查防抖动时间内的重复事件
			now := time.Now()
			if lastTimeVal, exists := w.lastEvents.Load(absPath); exists {
				if lastTime, ok := lastTimeVal.(time.Time); ok && now.Sub(lastTime) < DebounceTime {
					continue
				}
			}
			w.lastEvents.Store(absPath, now)

			// 处理文件事件
			if event.Has(fsnotify.Create) || event.Has(fsnotify.Write) || event.Has(fsnotify.Chmod) {
				// 添加延迟，等待文件写入完成
				time.Sleep(WriteDelay)

				// 检查文件是否存在
				if _, err := os.Stat(absPath); err != nil {
					w.handleError(fmt.Errorf("文件不存在或无法访问: %w", err))
					continue
				}

				// 检查文件是否真的变化
				if item, ok := w.watchMap.Load(absPath); ok {
					watchItem := item.(watchItem[T])

					// 记录变更前的数据
					oldData, err := json.Marshal(watchItem.target)
					if err != nil {
						w.handleError(fmt.Errorf("序列化原数据失败: %w", err))
						continue
					}

					if err := w.loadFunc(watchItem.path, watchItem.target); err != nil {
						w.handleError(fmt.Errorf("重新加载失败: %w", err))
						continue
					}

					// 记录变更后的数据
					newData, err := json.Marshal(watchItem.target)
					if err != nil {
						w.handleError(fmt.Errorf("序列化新数据失败: %w", err))
						continue
					}

					if !reflect.DeepEqual(oldData, newData) {
						fmt.Printf("文件已更新: %s\n", absPath)
					}
				}
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			w.handleError(err)
		}
	}
}

// LoadAndWatch 加载并监听文件
func (w *FileWatcher[T]) LoadAndWatch(filename string, target T) error {
	// 获取文件的绝对路径
	absPath, err := FindConfigFile(filename)
	if err != nil {
		return err
	}

	// 先加载文件
	if err := w.loadFunc(absPath, target); err != nil {
		return err
	}

	// 存储监听信息
	w.watchMap.Store(absPath, watchItem[T]{
		path:   absPath,
		target: target,
	})

	// 添加目录监听
	dirPath := filepath.Dir(absPath)
	if err := w.watcher.Add(dirPath); err != nil {
		return fmt.Errorf("添加文件监听失败: %w", err)
	}

	return nil
}

// Stop 停止监听
func (w *FileWatcher[T]) Stop() {
	close(w.stopChan)
	w.watcher.Close()
}
