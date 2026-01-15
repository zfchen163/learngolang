package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

/*
文件同步 / 目录监听工具
生产级示例：监听文件变更并自动同步

功能：
1. 监听目录文件变更
2. 自动同步到目标目录
3. 支持创建、修改、删除
4. 排除特定文件/目录
5. 日志记录

技术要点：
- fsnotify 文件系统事件
- 文件同步
- 并发安全
*/

// FileWatcher 文件监听器
type FileWatcher struct {
	sourceDir  string
	targetDir  string
	excludes   []string
	watcher    *fsnotify.Watcher
	mu         sync.Mutex
	syncQueue  chan string
}

// NewFileWatcher 创建监听器
func NewFileWatcher(sourceDir, targetDir string, excludes []string) (*FileWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	fw := &FileWatcher{
		sourceDir: sourceDir,
		targetDir: targetDir,
		excludes:  excludes,
		watcher:   watcher,
		syncQueue: make(chan string, 100),
	}

	return fw, nil
}

// shouldExclude 检查是否应该排除
func (fw *FileWatcher) shouldExclude(path string) bool {
	for _, exclude := range fw.excludes {
		if matched, _ := filepath.Match(exclude, filepath.Base(path)); matched {
			return true
		}
	}
	return false
}

// SyncFile 同步文件
func (fw *FileWatcher) SyncFile(sourcePath string) error {
	relPath, err := filepath.Rel(fw.sourceDir, sourcePath)
	if err != nil {
		return err
	}

	targetPath := filepath.Join(fw.targetDir, relPath)

	// 创建目标目录
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}

	// 读取源文件
	data, err := ioutil.ReadFile(sourcePath)
	if err != nil {
		// 如果源文件不存在，删除目标文件
		if os.IsNotExist(err) {
			os.Remove(targetPath)
			log.Printf("删除: %s", targetPath)
			return nil
		}
		return err
	}

	// 写入目标文件
	if err := ioutil.WriteFile(targetPath, data, 0644); err != nil {
		return err
	}

	log.Printf("同步: %s -> %s", sourcePath, targetPath)
	return nil
}

// Watch 开始监听
func (fw *FileWatcher) Watch() error {
	// 添加源目录及其子目录
	err := filepath.Walk(fw.sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if fw.shouldExclude(path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.IsDir() {
			return fw.watcher.Add(path)
		}
		return nil
	})

	if err != nil {
		return err
	}

	// 启动同步协程
	go fw.syncWorker()

	// 处理事件
	go func() {
		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}

				if fw.shouldExclude(event.Name) {
					continue
				}

				// 处理事件
				if event.Op&fsnotify.Create == fsnotify.Create {
					info, err := os.Stat(event.Name)
					if err == nil && info.IsDir() {
						fw.watcher.Add(event.Name)
					}
					fw.syncQueue <- event.Name
				}

				if event.Op&fsnotify.Write == fsnotify.Write {
					fw.syncQueue <- event.Name
				}

				if event.Op&fsnotify.Remove == fsnotify.Remove {
					fw.syncQueue <- event.Name
				}

			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				log.Printf("监听错误: %v", err)
			}
		}
	}()

	return nil
}

// syncWorker 同步工作协程
func (fw *FileWatcher) syncWorker() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	pending := make(map[string]bool)

	for {
		select {
		case path := <-fw.syncQueue:
			pending[path] = true

		case <-ticker.C:
			for path := range pending {
				if err := fw.SyncFile(path); err != nil {
					log.Printf("同步失败: %v", err)
				}
				delete(pending, path)
			}
		}
	}
}

// InitialSync 初始同步
func (fw *FileWatcher) InitialSync() error {
	return filepath.Walk(fw.sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if fw.shouldExclude(path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !info.IsDir() {
			return fw.SyncFile(path)
		}

		return nil
	})
}

// Close 关闭监听器
func (fw *FileWatcher) Close() error {
	return fw.watcher.Close()
}

func main() {
	var (
		sourceDir = flag.String("source", ".", "源目录")
		targetDir = flag.String("target", "./sync", "目标目录")
		excludes  = flag.String("exclude", "*.tmp,*.log,.git", "排除文件（逗号分隔）")
		initSync  = flag.Bool("init", false, "执行初始同步")
	)

	flag.Parse()

	excludeList := []string{}
	if *excludes != "" {
		for _, e := range []rune(*excludes) {
			if e != ',' {
				excludeList = append(excludeList, string(e))
			}
		}
		excludeList = []string{"*.tmp", "*.log", ".git"}
	}

	watcher, err := NewFileWatcher(*sourceDir, *targetDir, excludeList)
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	// 初始同步
	if *initSync {
		fmt.Println("执行初始同步...")
		if err := watcher.InitialSync(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("初始同步完成")
	}

	// 开始监听
	fmt.Printf("监听目录: %s\n", *sourceDir)
	fmt.Printf("同步到: %s\n", *targetDir)
	fmt.Println("按 Ctrl+C 退出")

	if err := watcher.Watch(); err != nil {
		log.Fatal(err)
	}

	// 保持运行
	select {}
}

/*
测试方法：

1. 安装依赖：
   go get github.com/fsnotify/fsnotify

2. 编译：
   go build -o file-sync-watcher main.go

3. 运行：
   ./file-sync-watcher -source ./source -target ./target -init

4. 测试：
   - 在 source 目录创建文件
   - 修改文件
   - 删除文件
   - 观察 target 目录同步情况

5. 排除文件：
   ./file-sync-watcher -source ./source -target ./target -exclude "*.tmp,*.log"

性能：
- 实时监听文件变更
- 500ms 批量同步
- 支持大文件同步

安装依赖：
go get github.com/fsnotify/fsnotify
*/
