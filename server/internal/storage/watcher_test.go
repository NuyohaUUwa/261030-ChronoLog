package storage

import (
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
