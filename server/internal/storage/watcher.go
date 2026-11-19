package storage

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type fileSnapshot struct {
	email       string
	noteID      string
	modTimeNano int64
	size        int64
}

// FileWatcher 跨平台无 CGO 轮询监听器，实时同步外部增删改的 Markdown 笔记至 SQLite 索引
type FileWatcher struct {
	baseDataDir  string
	mdStore      *MarkdownStore
	indexMgr     *IndexManager
	accountStore *AccountStore
	loc          *time.Location
	pollInterval time.Duration

	snapshots map[string]fileSnapshot
	mu        sync.Mutex
	stopChan  chan struct{}
	running   bool
	wg        sync.WaitGroup
}

func NewFileWatcher(
	baseDataDir string,
	mdStore *MarkdownStore,
	indexMgr *IndexManager,
	accountStore *AccountStore,
	loc *time.Location,
	pollInterval time.Duration,
) *FileWatcher {
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}
	if loc == nil {
		loc = time.Local
	}
	return &FileWatcher{
		baseDataDir:  baseDataDir,
		mdStore:      mdStore,
		indexMgr:     indexMgr,
		accountStore: accountStore,
		loc:          loc,
		pollInterval: pollInterval,
		snapshots:    make(map[string]fileSnapshot),
	}
}

// Start 建立初始文件快照并启动后台轮询同步协程
func (w *FileWatcher) Start() {
	w.mu.Lock()
	if w.running {
		w.mu.Unlock()
		return
	}
	w.running = true
	w.stopChan = make(chan struct{})
	w.snapshots = w.scanDisk()
	stopCh := w.stopChan
	w.mu.Unlock()

	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		ticker := time.NewTicker(w.pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				w.syncOnce()
			}
		}
	}()
}

// Stop 安全停止文件监听协程（幂等）
func (w *FileWatcher) Stop() {
	w.mu.Lock()
	if !w.running {
		w.mu.Unlock()
		return
	}
	w.running = false
	close(w.stopChan)
	w.mu.Unlock()

	w.wg.Wait()
}

func (w *FileWatcher) scanDisk() map[string]fileSnapshot {
	result := make(map[string]fileSnapshot)
	usersDir := filepath.Join(w.baseDataDir, "users")
	users, err := ListUserDirs(usersDir)
	if err != nil {
		return result
	}

	for _, userDir := range users {
		safeEmail, err := SanitizeEmail(userDir)
		if err != nil {
			continue
		}
		notesDir := filepath.Join(usersDir, userDir, "notes")
		entries, err := os.ReadDir(notesDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			noteID := strings.TrimSuffix(entry.Name(), ".md")
			if err := ValidateNoteID(noteID); err != nil {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			key := safeEmail + "/" + noteID
			result[key] = fileSnapshot{
				email:       safeEmail,
				noteID:      noteID,
				modTimeNano: info.ModTime().UnixNano(),
				size:        info.Size(),
			}
		}
	}
	return result
}

func (w *FileWatcher) syncOnce() {
	current := w.scanDisk()

	w.mu.Lock()
	prev := w.snapshots
	w.mu.Unlock()

	next := make(map[string]fileSnapshot, len(current))
	for k, v := range prev {
		next[k] = v
	}

	// 1. 检测新增与修改文件
	for key, curSnap := range current {
		oldSnap, exists := prev[key]
		if !exists || oldSnap.modTimeNano != curSnap.modTimeNano || oldSnap.size != curSnap.size {
			note, err := w.mdStore.ReadNote(curSnap.email, curSnap.noteID)
			if err != nil {
				log.Printf("[FileWatcher] 读取外部变更笔记失败 %s: %v", curSnap.noteID, err)
				continue
			}
			// 统一以文件名 stem 为权威索引主键，防止缺省或不一致的 id 导致删除时幽灵索引残留
			if strings.TrimSpace(note.ID) == "" || note.ID != curSnap.noteID {
				note.ID = curSnap.noteID
			}
			idx, err := w.indexMgr.GetUserIndex(curSnap.email)
			if err != nil {
				log.Printf("[FileWatcher] 获取用户索引失败: %v", err)
				continue
			}
			userLoc := w.loc
			if w.accountStore != nil {
				userLoc = w.accountStore.LoadUserLocation(curSnap.email, w.loc)
			}
			if err := idx.IndexNote(note, userLoc); err != nil {
				log.Printf("[FileWatcher] 同步索引笔记失败 %s: %v", curSnap.noteID, err)
				continue
			}
			next[key] = curSnap
		}
	}

	// 2. 检测已删除文件
	for key, oldSnap := range prev {
		if _, stillExists := current[key]; !stillExists {
			idx, err := w.indexMgr.GetUserIndex(oldSnap.email)
			if err != nil {
				log.Printf("[FileWatcher] 获取用户索引失败: %v", err)
				continue
			}
			if err := idx.DeleteNoteIndex(oldSnap.noteID); err != nil {
				log.Printf("[FileWatcher] 删除索引笔记失败 %s: %v", oldSnap.noteID, err)
				continue
			}
			delete(next, key)
		}
	}

	w.mu.Lock()
	w.snapshots = next
	w.mu.Unlock()
}
