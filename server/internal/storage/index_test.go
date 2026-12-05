package storage

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUserIndex_FTS5AndCalendarSummary(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "chronolog_index_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	mgr := NewIndexManager(tempDir)
	email := "bob@example.com"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	idx, err := mgr.GetUserIndex(email)
	if err != nil {
		t.Fatalf("GetUserIndex 失败: %v", err)
	}

	note1 := &Note{
		NoteFrontMatter: NoteFrontMatter{
			ID:               "20261106_100000_1111",
			CreatedAt:        "2026-11-06T10:00:00+08:00",
			UpdatedAt:        "2026-11-06T10:00:00+08:00",
			RawContent:       "今天给李总发了报价单",
			ProcessingStatus: "ready",
			Tags:             []string{"工作/商务", "项目/李总"},
			Reminders: []Reminder{
				{
					ID:                 "rem_01",
					Title:              "跟进李总报价单反馈",
					RemindAt:           "2026-11-07T14:00:00+08:00",
					Status:             "pending",
					NotificationStatus: "pending",
				},
			},
		},
		PolishedContent: "### 今日商务进展\n- 发送李总报价单",
	}

	note2 := &Note{
		NoteFrontMatter: NoteFrontMatter{
			ID:               "20261106_150000_2222",
			CreatedAt:        "2026-11-06T15:00:00+08:00",
			UpdatedAt:        "2026-11-06T15:00:00+08:00",
			RawContent:       "晚上去健身房跑步五公里",
			ProcessingStatus: "ready",
			Tags:             []string{"生活/健康"},
			Reminders:        []Reminder{},
		},
		PolishedContent: "今日跑步 5 公里打卡",
	}

	if err := idx.IndexNote(note1, loc); err != nil {
		t.Fatalf("IndexNote 1 失败: %v", err)
	}
	if err := idx.IndexNote(note2, loc); err != nil {
		t.Fatalf("IndexNote 2 失败: %v", err)
	}

	// 1. 全文检索 FTS5 测试
	notes, total, err := idx.QueryNotes(NoteFilter{Keyword: "报价单"})
	if err != nil {
		t.Fatalf("FTS5 检索失败: %v", err)
	}
	if total != 1 || len(notes) != 1 || notes[0].ID != note1.ID {
		t.Fatalf("FTS5 预期检索到 1 条笔记, 实际: %d", total)
	}

	// 1.1 短词检索测试 (1-2 字符)
	shortNotes, shortTotal, err := idx.QueryNotes(NoteFilter{Keyword: "报价"})
	if err != nil || shortTotal != 1 || len(shortNotes) != 1 {
		t.Fatalf("短词检索失败: %v, total: %d", err, shortTotal)
	}

	// 2. 标签检索测试
	tagNotes, totalTag, err := idx.QueryNotes(NoteFilter{Tag: "工作/商务"})
	if err != nil || totalTag != 1 {
		t.Fatalf("Tag 检索失败: %v, total: %d", err, totalTag)
	}
	if tagNotes[0].ID != note1.ID {
		t.Fatalf("Tag 检索匹配错误")
	}

	// 3. 日历聚合测试
	summary, err := idx.GetCalendarSummary(2026, 11, loc)
	if err != nil {
		t.Fatalf("GetCalendarSummary 失败: %v", err)
	}

	if len(summary.ActiveDates) != 1 || summary.ActiveDates[0] != "2026-11-06" {
		t.Fatalf("活跃打卡日期预期包含 2026-11-06, 得到: %v", summary.ActiveDates)
	}

	if len(summary.ReminderDates) != 1 || summary.ReminderDates[0].Date != "2026-11-07" {
		t.Fatalf("提醒日期预期包含 2026-11-07, 得到: %v", summary.ReminderDates)
	}
	if !summary.ReminderDates[0].HasPending {
		t.Fatalf("提醒日期应标注 has_pending=true")
	}

	// 4. 用户常用标签统计
	tagCounts, err := idx.GetUserTags()
	if err != nil {
		t.Fatalf("GetUserTags 失败: %v", err)
	}
	if len(tagCounts) != 3 {
		t.Fatalf("预期 3 个不重复标签, 得到: %d", len(tagCounts))
	}

	// 5. 索引重建验证（先删除物理文件索引，然后从内存对象全量恢复）
	if err := idx.RebuildIndex([]*Note{note1, note2}, loc); err != nil {
		t.Fatalf("RebuildIndex 失败: %v", err)
	}
	rebuiltNotes, rebuiltTotal, err := idx.QueryNotes(NoteFilter{})
	if err != nil || rebuiltTotal != 2 {
		t.Fatalf("重建索引后查询数量不符合预期: %v, %d", err, rebuiltTotal)
	}
	if len(rebuiltNotes) != 2 {
		t.Fatalf("重建索引返回的笔记切片长度不符合预期: %d", len(rebuiltNotes))
	}
	_ = filepath.Base(tempDir)
}

func TestUserIndex_MigrationHierarchyTagsHeatmapAndInsights(t *testing.T) {
	tempDir := t.TempDir()
	email := "insights@test.local"
	userDir := filepath.Join(tempDir, "users", email)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 1. 构造旧版 notes_meta 表（无 unlock_at 与 mood），验证 GetUserIndex 幂等迁移
	legacyDB, err := sql.Open("sqlite", filepath.Join(userDir, "index.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE notes_meta (
			id TEXT PRIMARY KEY,
			created_at TEXT NOT NULL,
			date_str TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			processing_status TEXT NOT NULL,
			failure_reason TEXT NOT NULL DEFAULT '',
			raw_content TEXT NOT NULL,
			polished_content TEXT NOT NULL,
			tags_json TEXT NOT NULL,
			reminders_json TEXT NOT NULL
		);
	`)
	if err != nil {
		legacyDB.Close()
		t.Fatal(err)
	}
	legacyDB.Close()

	mgr := NewIndexManager(tempDir)
	defer mgr.Close()

	idx, err := mgr.GetUserIndex(email)
	if err != nil {
		t.Fatalf("GetUserIndex 幂等迁移失败: %v", err)
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 11, 19, 23, 30, 0, 0, loc)

	notes := []*Note{
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n1",
				CreatedAt:        "2026-11-17T08:00:00+08:00",
				UpdatedAt:        "2026-11-17T08:00:00+08:00",
				RawContent:       "第一天记录",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/架构", "技术/Go"},
				Reminders: []Reminder{
					{ID: "r1", Title: "任务1", RemindAt: "2026-11-18T10:00:00+08:00", Status: "completed"},
					{ID: "r2", Title: "任务2", RemindAt: "2026-11-18T12:00:00+08:00", Status: "completed"},
				},
				Mood: "sunny",
			},
			PolishedContent: "第一天记录整理内容，字数比较长一些用于测试统计。",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n2",
				CreatedAt:        "2026-11-18T23:10:00+08:00",
				UpdatedAt:        "2026-11-18T23:10:00+08:00",
				RawContent:       "第二天记录",
				ProcessingStatus: "ready",
				Tags:             []string{"工作", "生活/读书"},
				Reminders: []Reminder{
					{ID: "r3", Title: "任务3", RemindAt: "2026-11-19T09:00:00+08:00", Status: "completed"},
					{ID: "r4", Title: "任务4", RemindAt: "2026-11-19T14:00:00+08:00", Status: "completed"},
					{ID: "r5", Title: "任务5", RemindAt: "2026-11-19T18:00:00+08:00", Status: "completed"},
				},
				UnlockAt: "2026-11-19T00:00:00+08:00", // 已解锁胶囊
				Mood:     "calm",
			},
			PolishedContent: "第二天夜深人静整理一下工作和读书笔记。",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n3",
				CreatedAt:        "2026-11-19T23:20:00+08:00",
				UpdatedAt:        "2026-11-19T23:20:00+08:00",
				RawContent:       "第三天胶囊",
				ProcessingStatus: "ready",
				Tags:             []string{"时光/未来"},
				Reminders: []Reminder{
					{ID: "r6", Title: "未完成待办", RemindAt: "2026-11-20T09:00:00+08:00", Status: "pending"},
				},
				UnlockAt: "2027-01-01T00:00:00+08:00", // 未解锁胶囊
				Mood:     "sunny",
			},
			PolishedContent: "写给明年的一封信。",
		},
	}
	for _, n := range notes {
		if err := idx.IndexNote(n, loc); err != nil {
			t.Fatalf("IndexNote %s 失败: %v", n.ID, err)
		}
	}

	// 验证父节点层级标签前缀匹配（"工作" 匹配 "工作/架构" 和 "工作"）
	workNotes, workTotal, err := idx.QueryNotes(NoteFilter{Tag: "工作"})
	if err != nil || workTotal != 2 || len(workNotes) != 2 {
		t.Fatalf("层级标签父节点过滤失败: total=%d, err=%v", workTotal, err)
	}

	// 验证热力图统计
	hm, err := idx.GetHeatmap(2026, loc, now)
	if err != nil {
		t.Fatalf("GetHeatmap 失败: %v", err)
	}
	if hm.Year != 2026 || hm.TotalNotes != 3 || hm.ActiveDays != 3 || hm.CurrentStreak != 3 || hm.LongestStreak != 3 {
		t.Fatalf("热力图聚合结果异常: %+v", hm)
	}
	if len(hm.Days) != 365 {
		t.Fatalf("2026 年应包含 365 天条目, 实际: %d", len(hm.Days))
	}

	// 验证全景洞察与 6 枚徽章
	ins, err := idx.GetInsights(loc, now)
	if err != nil {
		t.Fatalf("GetInsights 失败: %v", err)
	}
	if ins.TotalNotes != 3 || ins.ActiveDays != 3 || ins.CurrentStreak != 3 || ins.LongestStreak != 3 {
		t.Fatalf("基础计数异常: %+v", ins)
	}
	if ins.RemindersTotal != 6 || ins.RemindersCompleted != 5 || ins.CompletionRate != 83.3 {
		t.Fatalf("待办完成率统计异常: %+v", ins)
	}
	if ins.TimeCapsuleTotal != 2 || ins.TimeCapsuleUnlocked != 1 || ins.TimeCapsuleLocked != 1 {
		t.Fatalf("时光胶囊统计异常: %+v", ins)
	}
	if ins.MoodDistribution["sunny"] != 2 || ins.MoodDistribution["calm"] != 1 {
		t.Fatalf("情绪分布异常: %+v", ins.MoodDistribution)
	}
	if ins.PeakHour != 23 || ins.PersonaTitle != "深夜灵感捕手" {
		t.Fatalf("活跃时段或人格称号异常: peak=%d persona=%s", ins.PeakHour, ins.PersonaTitle)
	}
	if len(ins.Badges) != 6 {
		t.Fatalf("期望 6 枚成就徽章, 得到 %d", len(ins.Badges))
	}
	unlockedMap := make(map[string]bool)
	for _, b := range ins.Badges {
		unlockedMap[b.ID] = b.Unlocked
	}
	for _, id := range []string{"first_note", "streak_3", "tag_master", "todo_slayer", "time_traveler"} {
		if !unlockedMap[id] {
			t.Fatalf("徽章 %s 应当已解锁", id)
		}
	}
	if unlockedMap["word_smith"] {
		t.Fatalf("总字数不足 500 时 word_smith 应为未解锁")
	}
}

func TestUserIndex_ClientRequestIDMigrationAndLookup(t *testing.T) {
	tempDir := t.TempDir()
	email := "idem@test.local"
	userDir := filepath.Join(tempDir, "users", email)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 构造不含 client_request_id 列的旧版 index.db，验证幂等迁移与部分索引创建
	legacyDB, err := sql.Open("sqlite", filepath.Join(userDir, "index.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE notes_meta (
			id TEXT PRIMARY KEY,
			created_at TEXT NOT NULL,
			date_str TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			processing_status TEXT NOT NULL,
			failure_reason TEXT NOT NULL DEFAULT '',
			raw_content TEXT NOT NULL,
			polished_content TEXT NOT NULL,
			tags_json TEXT NOT NULL,
			reminders_json TEXT NOT NULL,
			unlock_at TEXT NOT NULL DEFAULT '',
			mood TEXT NOT NULL DEFAULT ''
		);
	`)
	if err != nil {
		legacyDB.Close()
		t.Fatal(err)
	}
	legacyDB.Close()

	mgr := NewIndexManager(tempDir)
	defer mgr.Close()

	idx, err := mgr.GetUserIndex(email)
	if err != nil {
		t.Fatalf("GetUserIndex 幂等迁移失败: %v", err)
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	n1 := &Note{
		NoteFrontMatter: NoteFrontMatter{
			ID:               "note_req_1",
			CreatedAt:        "2026-11-20T08:00:00+08:00",
			UpdatedAt:        "2026-11-20T08:00:00+08:00",
			RawContent:       "幂等测试笔记",
			ProcessingStatus: "ready",
			Tags:             []string{"测试"},
			Reminders:        []Reminder{},
			ClientRequestID:  "draft_abc_123",
		},
	}
	if err := idx.IndexNote(n1, loc); err != nil {
		t.Fatalf("IndexNote 失败: %v", err)
	}

	found, err := idx.FindNoteByClientRequestID("draft_abc_123")
	if err != nil || found == nil || found.ID != "note_req_1" || found.ClientRequestID != "draft_abc_123" {
		t.Fatalf("FindNoteByClientRequestID 失败: note=%+v err=%v", found, err)
	}
	if _, err := idx.FindNoteByClientRequestID("nonexistent"); err != ErrNoteNotFound {
		t.Fatalf("未命中 client_request_id 应返回 ErrNoteNotFound，得到: %v", err)
	}

	// RebuildIndex 应保留 client_request_id
	if err := idx.RebuildIndex([]*Note{n1}, loc); err != nil {
		t.Fatalf("RebuildIndex 失败: %v", err)
	}
	foundAfterRebuild, err := idx.FindNoteByClientRequestID("draft_abc_123")
	if err != nil || foundAfterRebuild.ID != "note_req_1" {
		t.Fatalf("RebuildIndex 后 client_request_id 丢失: note=%+v err=%v", foundAfterRebuild, err)
	}
}

func TestUserIndex_QueryNotesByDateRange(t *testing.T) {
	mgr := NewIndexManager(t.TempDir())
	defer mgr.Close()

	loc, _ := time.LoadLocation("Asia/Shanghai")
	idx, err := mgr.GetUserIndex("range@test.local")
	if err != nil {
		t.Fatalf("GetUserIndex 失败: %v", err)
	}

	seed := []*Note{
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_before",
				CreatedAt:        "2026-11-27T22:00:00+08:00",
				UpdatedAt:        "2026-11-27T22:00:00+08:00",
				RawContent:       "范围之前",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/后端"},
			},
			PolishedContent: "范围之前",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_day1_late",
				CreatedAt:        "2026-11-28T18:00:00+08:00",
				UpdatedAt:        "2026-11-28T18:00:00+08:00",
				RawContent:       "第一天晚",
				ProcessingStatus: "ready",
				Tags:             []string{"工作"},
			},
			PolishedContent: "第一天晚",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_day1_early",
				CreatedAt:        "2026-11-28T09:00:00+08:00",
				UpdatedAt:        "2026-11-28T09:00:00+08:00",
				RawContent:       "第一天早",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/后端/复盘"},
			},
			PolishedContent: "第一天早",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_day2_similar_tag",
				CreatedAt:        "2026-11-29T10:00:00+08:00",
				UpdatedAt:        "2026-11-29T10:00:00+08:00",
				RawContent:       "非子级相似标签",
				ProcessingStatus: "ready",
				Tags:             []string{"工作坊", "生活/读书"},
			},
			PolishedContent: "非子级相似标签",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_day3",
				CreatedAt:        "2026-12-04T11:00:00+08:00",
				UpdatedAt:        "2026-12-04T11:00:00+08:00",
				RawContent:       "结束日当天",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/前端"},
			},
			PolishedContent: "结束日当天",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_after",
				CreatedAt:        "2026-12-05T08:00:00+08:00",
				UpdatedAt:        "2026-12-05T08:00:00+08:00",
				RawContent:       "范围之后",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/后端"},
			},
			PolishedContent: "范围之后",
		},
	}

	for _, n := range seed {
		if err := idx.IndexNote(n, loc); err != nil {
			t.Fatalf("IndexNote %s 失败: %v", n.ID, err)
		}
	}

	// 1. 全标签日期范围查询：闭区间且按 created_at ASC 正序返回
	allInRange, err := idx.QueryNotesByDateRange("2026-11-28", "2026-12-04", "", 0)
	if err != nil {
		t.Fatalf("QueryNotesByDateRange 失败: %v", err)
	}
	wantAll := []string{"n_day1_early", "n_day1_late", "n_day2_similar_tag", "n_day3"}
	if len(allInRange) != len(wantAll) {
		t.Fatalf("预期命中 %d 条，实际 %d 条", len(wantAll), len(allInRange))
	}
	for i, w := range wantAll {
		if allInRange[i].ID != w {
			t.Fatalf("第 %d 条排序不符: got %s, want %s", i, allInRange[i].ID, w)
		}
	}

	// 2. 父层级标签过滤："工作" 精确匹配 "工作" 及子标签 "工作/..."，不误匹配 "工作坊"
	workNotes, err := idx.QueryNotesByDateRange("2026-11-28", "2026-12-04", "工作", 50)
	if err != nil {
		t.Fatalf("按标签过滤失败: %v", err)
	}
	wantWork := []string{"n_day1_early", "n_day1_late", "n_day3"}
	if len(workNotes) != len(wantWork) {
		t.Fatalf("预期工作标签命中 %d 条，实际 %d 条: %+v", len(wantWork), len(workNotes), workNotes)
	}
	for i, w := range wantWork {
		if workNotes[i].ID != w {
			t.Fatalf("工作标签第 %d 条不符: got %s, want %s", i, workNotes[i].ID, w)
		}
	}

	// 3. 限制条数 limit 生效
	limited, err := idx.QueryNotesByDateRange("2026-11-28", "2026-12-04", "工作", 2)
	if err != nil {
		t.Fatalf("limit 查询失败: %v", err)
	}
	if len(limited) != 2 || limited[0].ID != "n_day1_early" || limited[1].ID != "n_day1_late" {
		t.Fatalf("limit 截断异常: %+v", limited)
	}

	// 4. 空范围返回非 nil 空切片
	empty, err := idx.QueryNotesByDateRange("2025-01-01", "2025-01-02", "", 10)
	if err != nil {
		t.Fatalf("空范围查询失败: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("预期返回空切片, 实际: %#v", empty)
	}
}
