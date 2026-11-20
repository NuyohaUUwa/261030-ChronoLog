package storage

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitUntilCondition(t *testing.T, timeout time.Duration, cond func() bool, desc string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("等待超时 (%v): %s", timeout, desc)
}

func TestFileWatcher_SyncsExternalCreateModifyDelete(t *testing.T) {
	tempDir := t.TempDir()
	loc, _ := time.LoadLocation("Asia/Shanghai")

	mdStore := NewMarkdownStore(tempDir)
	indexMgr := NewIndexManager(tempDir)
	defer indexMgr.Close()

	email := "watcher@test.local"
	notesDir, err := mdStore.GetUserNotesDir(email)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		t.Fatal(err)
	}

	idx, err := indexMgr.GetUserIndex(email)
	if err != nil {
		t.Fatal(err)
	}

	watcher := NewFileWatcher(tempDir, mdStore, indexMgr, nil, loc, 50*time.Millisecond)
	watcher.Start()
	defer watcher.Stop()

	// 1. 外部直接写入新 Markdown 笔记
	noteID := "20261119_100000_ext1"
	notePath := filepath.Join(notesDir, noteID+".md")
	initialMD := `---
id: 20261119_100000_ext1
created_at: 2026-11-19T10:00:00+08:00
updated_at: 2026-11-19T10:00:00+08:00
revision: 1
raw_content: 外部编辑器创建的随手记
processing_status: ready
tags:
  - 外部同步/初始
reminders: []
mood: sunny
---

外部初始化正文内容
`
	if err := os.WriteFile(notePath, []byte(initialMD), 0644); err != nil {
		t.Fatal(err)
	}

	waitUntilCondition(t, 3*time.Second, func() bool {
		notes, total, err := idx.QueryNotes(NoteFilter{Keyword: "外部初始化正文"})
		return err == nil && total == 1 && len(notes) == 1 && notes[0].Mood == "sunny"
	}, "外部新建 Markdown 应被自动同步到索引")

	// 2. 外部修改已有 Markdown 笔记内容与标签
	time.Sleep(20 * time.Millisecond)
	updatedMD := `---
id: 20261119_100000_ext1
created_at: 2026-11-19T10:00:00+08:00
updated_at: 2026-11-19T10:05:00+08:00
revision: 2
raw_content: 外部编辑器创建的随手记
processing_status: ready
tags:
  - 外部同步/已更新
reminders: []
mood: calm
unlock_at: 2027-01-01T00:00:00+08:00
---

外部修改后的最新正文
`
	if err := os.WriteFile(notePath, []byte(updatedMD), 0644); err != nil {
		t.Fatal(err)
	}

	waitUntilCondition(t, 3*time.Second, func() bool {
		notes, total, err := idx.QueryNotes(NoteFilter{Keyword: "外部修改后的最新正文", Tag: "外部同步"})
		return err == nil && total == 1 && len(notes) == 1 && notes[0].Mood == "calm" && notes[0].UnlockAt == "2027-01-01T00:00:00+08:00"
	}, "外部修改 Markdown 应自动更新索引及标签/mood/unlock_at")

	// 3. 外部删除 Markdown 笔记
	if err := os.Remove(notePath); err != nil {
		t.Fatal(err)
	}

	waitUntilCondition(t, 3*time.Second, func() bool {
		_, total, err := idx.QueryNotes(NoteFilter{})
		return err == nil && total == 0
	}, "外部删除 Markdown 应自动清理索引")

	// 幂等 Stop 验证
	watcher.Stop()
	watcher.Stop()
}

func TestFileWatcher_MissingOrMismatchedIDNoGhostIndexOnDelete(t *testing.T) {
	tempDir := t.TempDir()
	loc, _ := time.LoadLocation("Asia/Shanghai")

	mdStore := NewMarkdownStore(tempDir)
	indexMgr := NewIndexManager(tempDir)
	defer indexMgr.Close()

	email := "ghost@test.local"
	notesDir, err := mdStore.GetUserNotesDir(email)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		t.Fatal(err)
	}
	idx, err := indexMgr.GetUserIndex(email)
	if err != nil {
		t.Fatal(err)
	}

	watcher := NewFileWatcher(tempDir, mdStore, indexMgr, nil, loc, 50*time.Millisecond)
	watcher.Start()
	defer watcher.Stop()

	// 写入缺少 id 字段的外部 Markdown 文件
	notePath := filepath.Join(notesDir, "20261119_noid_probe.md")
	noIDMD := `---
created_at: 2026-11-19T12:00:00+08:00
updated_at: 2026-11-19T12:00:00+08:00
raw_content: 无 ID 外部文件探针
processing_status: ready
tags: []
reminders: []
---

无 ID 外部正文
`
	if err := os.WriteFile(notePath, []byte(noIDMD), 0644); err != nil {
		t.Fatal(err)
	}

	waitUntilCondition(t, 3*time.Second, func() bool {
		notes, total, err := idx.QueryNotes(NoteFilter{})
		return err == nil && total == 1 && len(notes) == 1 && notes[0].ID == "20261119_noid_probe"
	}, "缺省 id 外部文件应按文件名主键建立索引")

	// 删除文件后不应残留幽灵索引
	if err := os.Remove(notePath); err != nil {
		t.Fatal(err)
	}
	waitUntilCondition(t, 3*time.Second, func() bool {
		_, total, err := idx.QueryNotes(NoteFilter{})
		return err == nil && total == 0
	}, "删除缺省 id 外部文件后不应残留幽灵索引")
}

type failingInfoDirEntry struct {
	name string
}

func (e failingInfoDirEntry) Name() string               { return e.name }
func (e failingInfoDirEntry) IsDir() bool                { return false }
func (e failingInfoDirEntry) Type() fs.FileMode          { return 0 }
func (e failingInfoDirEntry) Info() (fs.FileInfo, error) { return nil, errors.New("simulated stat I/O error") }

func TestFileWatcher_PreservesSnapshotsAndIndexOnScanErrors(t *testing.T) {
	tempDir := t.TempDir()
	loc, _ := time.LoadLocation("Asia/Shanghai")

	mdStore := NewMarkdownStore(tempDir)
	indexMgr := NewIndexManager(tempDir)
	defer indexMgr.Close()

	emailA := "scan_a@test.local"
	emailB := "scan_b@test.local"
	noteA1, err := mdStore.SaveNoteRaw(emailA, "用户 A 笔记 1", loc)
	if err != nil {
		t.Fatal(err)
	}
	noteA2, err := mdStore.SaveNoteRaw(emailA, "用户 A 笔记 2", loc)
	if err != nil {
		t.Fatal(err)
	}
	noteB1, err := mdStore.SaveNoteRaw(emailB, "用户 B 笔记 1", loc)
	if err != nil {
		t.Fatal(err)
	}

	idxA, err := indexMgr.GetUserIndex(emailA)
	if err != nil {
		t.Fatal(err)
	}
	idxB, err := indexMgr.GetUserIndex(emailB)
	if err != nil {
		t.Fatal(err)
	}
	if err := idxA.IndexNote(noteA1, loc); err != nil {
		t.Fatal(err)
	}
	if err := idxA.IndexNote(noteA2, loc); err != nil {
		t.Fatal(err)
	}
	if err := idxB.IndexNote(noteB1, loc); err != nil {
		t.Fatal(err)
	}

	watcher := NewFileWatcher(tempDir, mdStore, indexMgr, nil, loc, time.Hour)
	initScan := watcher.scanDisk()
	if initScan.globalErr != nil || len(initScan.snapshots) != 3 {
		t.Fatalf("初始扫描失败: globalErr=%v snapshots=%d", initScan.globalErr, len(initScan.snapshots))
	}
	watcher.snapshots = initScan.snapshots

	// 1. 全局 ListUserDirs 异常：跳过本轮同步，保留全部快照与索引
	watcher.listUserDirsFn = func(string) ([]string, error) {
		return nil, errors.New("simulated users root I/O error")
	}
	watcher.syncOnce()
	if _, totalA, err := idxA.QueryNotes(NoteFilter{}); err != nil || totalA != 2 {
		t.Fatalf("全局扫描失败时不应删除用户 A 索引，得到 total=%d err=%v", totalA, err)
	}
	if _, totalB, err := idxB.QueryNotes(NoteFilter{}); err != nil || totalB != 1 {
		t.Fatalf("全局扫描失败时不应删除用户 B 索引，得到 total=%d err=%v", totalB, err)
	}
	if len(watcher.snapshots) != 3 {
		t.Fatalf("全局扫描失败时应保留 3 条快照，实际 %d", len(watcher.snapshots))
	}
	watcher.listUserDirsFn = nil

	// 2. 单用户 notesDir 读取异常：仅用户 A 跳过删除保留旧快照，用户 B 仍正常同步
	notesDirA, _ := mdStore.GetUserNotesDir(emailA)
	watcher.readDirFn = func(dir string) ([]os.DirEntry, error) {
		if filepath.Clean(dir) == filepath.Clean(notesDirA) {
			return nil, errors.New("simulated permission denied")
		}
		return os.ReadDir(dir)
	}
	watcher.syncOnce()
	if _, totalA, err := idxA.QueryNotes(NoteFilter{}); err != nil || totalA != 2 {
		t.Fatalf("用户 A 目录扫描失败时不应删除其索引，得到 total=%d err=%v", totalA, err)
	}
	if _, existsA1 := watcher.snapshots[emailA+"/"+noteA1.ID]; !existsA1 {
		t.Fatalf("用户 A 目录扫描失败时应保留快照 %s", noteA1.ID)
	}

	// 3. 单文件 entry.Info() 异常：跳过该文件删除，保留索引与旧快照，但同目录其他真实删除的文件不受阻塞
	watcher.readDirFn = func(dir string) ([]os.DirEntry, error) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		if filepath.Clean(dir) == filepath.Clean(notesDirA) {
			wrapped := make([]os.DirEntry, 0, len(entries))
			for _, ent := range entries {
				if ent.Name() == noteA1.ID+".md" {
					wrapped = append(wrapped, failingInfoDirEntry{name: ent.Name()})
				} else {
					wrapped = append(wrapped, ent)
				}
			}
			return wrapped, nil
		}
		return entries, nil
	}
	// 真实删除 noteA2，同时 noteA1 的 Info() 报错
	if err := mdStore.DeleteNote(emailA, noteA2.ID); err != nil {
		t.Fatal(err)
	}
	watcher.syncOnce()
	notesAfter, totalA, err := idxA.QueryNotes(NoteFilter{})
	if err != nil || totalA != 1 || notesAfter[0].ID != noteA1.ID {
		t.Fatalf("noteA1 Info() 失败时应保留 noteA1 索引并删除已移除的 noteA2，得到 total=%d notes=%+v err=%v", totalA, notesAfter, err)
	}
	if _, existsA1 := watcher.snapshots[emailA+"/"+noteA1.ID]; !existsA1 {
		t.Fatalf("noteA1 Info() 失败时应保留 noteA1 快照")
	}

	// 4. 恢复正常读取后，若 noteA1 真实被删除，则正常清理索引
	watcher.readDirFn = nil
	if err := mdStore.DeleteNote(emailA, noteA1.ID); err != nil {
		t.Fatal(err)
	}
	watcher.syncOnce()
	if _, totalA, err := idxA.QueryNotes(NoteFilter{}); err != nil || totalA != 0 {
		t.Fatalf("恢复后真实删除 noteA1 应清理索引，得到 total=%d err=%v", totalA, err)
	}
}
