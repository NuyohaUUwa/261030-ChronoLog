package storage

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestReminderDateUsesTimezoneAndNotTitle(t *testing.T) {
	mgr := NewIndexManager(t.TempDir())
	idx, err := mgr.GetUserIndex("a@test.local")
	if err != nil {
		t.Fatal(err)
	}
	defer idx.db.Close()
	loc := time.FixedZone("CST", 8*3600)
	n := &Note{NoteFrontMatter: NoteFrontMatter{ID: "test", CreatedAt: "2026-11-01T10:00:00+08:00", UpdatedAt: "2026-11-01T10:00:00+08:00", Tags: []string{}, Reminders: []Reminder{{Title: "2026-11-09", RemindAt: "2026-11-06T18:00:00Z"}}}}
	if err := idx.IndexNote(n, loc); err != nil {
		t.Fatal(err)
	}
	for day, want := range map[string]int{"2026-11-07": 1, "2026-11-06": 0, "2026-11-09": 0} {
		_, total, err := idx.QueryNotes(NoteFilter{Date: day})
		if err != nil || total != want {
			t.Fatalf("%s: %d %v", day, total, err)
		}
	}
	n.Reminders = []Reminder{}
	n.PolishedContent = "外部修改"
	if err := idx.RebuildIndex([]*Note{n}, loc); err != nil {
		t.Fatal(err)
	}
	_, count, _ := idx.QueryNotes(NoteFilter{Date: "2026-11-07"})
	if count != 0 {
		t.Fatal("stale reminder date")
	}
	_, count, _ = idx.QueryNotes(NoteFilter{Keyword: "外部修改"})
	if count != 1 {
		t.Fatal("stale content")
	}
}

func TestGetCalendarOverview_StatsSortingCapsulesAndTimezone(t *testing.T) {
	mgr := NewIndexManager(t.TempDir())
	defer mgr.Close()

	idx, err := mgr.GetUserIndex("overview@test.local")
	if err != nil {
		t.Fatal(err)
	}

	shLoc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 12, 5, 14, 0, 0, 0, shLoc)

	// 空库校验：切片必须为非 nil 空切片（序列化为 [] 而非 null）
	emptyRes, err := idx.GetCalendarOverview(7, 8, 20, now, shLoc)
	if err != nil {
		t.Fatalf("空库 GetCalendarOverview 失败: %v", err)
	}
	if emptyRes.RecentNotes == nil || emptyRes.UpcomingReminders == nil {
		t.Fatalf("空库切片不得为 nil: %+v", emptyRes)
	}
	rawEmpty, _ := json.Marshal(emptyRes)
	if strings.Contains(string(rawEmpty), `"recent_notes":null`) || strings.Contains(string(rawEmpty), `"upcoming_reminders":null`) {
		t.Fatalf("JSON 不得出现 null 切片: %s", string(rawEmpty))
	}

	notes := []*Note{
		// 窗口前（2026-11-28），不计入近7天笔记数，但其已完成待办在 2026-12-01 应计入 completed_todos_last_7d，且有一个未来待办
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_old",
				CreatedAt:        "2026-11-28T10:00:00+08:00",
				UpdatedAt:        "2026-11-28T10:00:00+08:00",
				RawContent:       "老笔记原稿",
				ProcessingStatus: "ready",
				Tags:             []string{"规划"},
				Mood:             "calm",
				Reminders: []Reminder{
					{ID: "r_old_done", Title: "窗口内完成旧笔记待办", RemindAt: "2026-12-01T09:00:00+08:00", Status: "completed"},
					{ID: "r_overdue", Title: "已逾期待办", RemindAt: "2026-12-05T13:59:59+08:00", Status: "pending"},
					{ID: "r_future", Title: "未来待办", RemindAt: "2026-12-06T09:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "旧笔记整理正文",
		},
		// 跨零点 UTC 时间：2026-11-28T16:30:00Z == 2026-11-29T00:30:00+08:00（刚好落在近7天窗口起点 2026-11-29）
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_tz_boundary",
				CreatedAt:        "2026-11-28T16:30:00Z",
				UpdatedAt:        "2026-11-28T16:30:00Z",
				RawContent:       "跨零点记录",
				ProcessingStatus: "ready",
				Tags:             []string{"边界"},
				Mood:             "focus",
				Reminders: []Reminder{
					{ID: "r_boundary_exact", Title: "刚好到点未逾期", RemindAt: "2026-12-05T14:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "跨零点整理",
		},
		// 同一天（2026-12-05）的未解锁时光胶囊：计入 notes_last_7d / active_days，但完全脱敏且排除其待办
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_capsule_locked",
				CreatedAt:        "2026-12-05T10:00:00+08:00",
				UpdatedAt:        "2026-12-05T10:00:00+08:00",
				RawContent:       "机密胶囊原稿SECRET_RAW",
				ProcessingStatus: "ready",
				Tags:             []string{"SECRET_TAG"},
				Mood:             "secret_mood",
				UnlockAt:         "2026-12-10T00:00:00+08:00",
				Reminders: []Reminder{
					{ID: "r_cap_done", Title: "SECRET_DONE", RemindAt: "2026-12-05T09:00:00+08:00", Status: "completed"},
					{ID: "r_cap_pending", Title: "SECRET_PENDING", RemindAt: "2026-12-05T08:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "机密胶囊正文SECRET_POLISHED",
		},
		// 最新已解锁笔记（使用无偏移本地时间格式验证 ParseTimestampFlexible）
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_latest",
				CreatedAt:        "2026-12-05T12:30",
				UpdatedAt:        "2026-12-05T12:30",
				RawContent:       "今日午间总结",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/架构", "复盘"},
				Mood:             "sunny",
				Reminders: []Reminder{
					{ID: "r_today_done", Title: "今天已完成", RemindAt: "2026-12-05T11:00:00+08:00", Status: "completed"},
					{ID: "r_cancelled", Title: "已取消不入待办", RemindAt: "2026-12-05T12:00:00+08:00", Status: "cancelled"},
				},
			},
			PolishedContent: "完成了日历概览接口设计与评审",
		},
	}

	for _, n := range notes {
		if err := idx.IndexNote(n, shLoc); err != nil {
			t.Fatal(err)
		}
	}

	// 测试 upcoming_limit=2 截断，但 pending_total=3、overdue_count=1 仍统计全量已解锁待办
	ov, err := idx.GetCalendarOverview(7, 10, 2, now, shLoc)
	if err != nil {
		t.Fatalf("GetCalendarOverview 失败: %v", err)
	}
	if ov.Today != "2026-12-05" || ov.RecentDays != 7 {
		t.Fatalf("基础日期字段异常: %+v", ov)
	}
	if ov.PastStats.NotesLast7d != 3 || ov.PastStats.ActiveDaysLast7d != 2 || ov.PastStats.CompletedTodosLast7d != 2 {
		t.Fatalf("past_stats 统计异常（期望 3/2/2）: %+v", ov.PastStats)
	}
	if ov.PendingTotal != 3 || ov.OverdueCount != 1 {
		t.Fatalf("pending_total/overdue_count 异常（期望 3/1）: pending=%d overdue=%d", ov.PendingTotal, ov.OverdueCount)
	}
	if len(ov.UpcomingReminders) != 2 {
		t.Fatalf("upcoming_limit=2 期望返回 2 条，实际 %d", len(ov.UpcomingReminders))
	}
	if ov.UpcomingReminders[0].RemID != "r_overdue" || !ov.UpcomingReminders[0].IsOverdue {
		t.Fatalf("第 1 条应为已逾期的 r_overdue，实际 %+v", ov.UpcomingReminders[0])
	}
	if ov.UpcomingReminders[1].RemID != "r_boundary_exact" || ov.UpcomingReminders[1].IsOverdue {
		t.Fatalf("第 2 条应为未逾期的 r_boundary_exact，实际 %+v", ov.UpcomingReminders[1])
	}

	// 确认 recent_notes 按 created_at DESC 排列且未解锁胶囊完全脱敏
	if len(ov.RecentNotes) != 4 || ov.RecentNotes[0].ID != "n_latest" || ov.RecentNotes[1].ID != "n_capsule_locked" {
		t.Fatalf("recent_notes 排序异常: %+v", ov.RecentNotes)
	}
	locked := ov.RecentNotes[1]
	if !locked.IsLockedCapsule || locked.Preview != lockedCapsuleOverviewPreview || len(locked.Tags) != 0 || locked.Mood != "" || locked.CompletedRemindersCount != 0 || locked.PendingRemindersCount != 0 {
		t.Fatalf("未解锁胶囊脱敏失败: %+v", locked)
	}
	rawJSON, _ := json.Marshal(ov)
	for _, secret := range []string{"SECRET_RAW", "SECRET_POLISHED", "SECRET_TAG", "secret_mood", "SECRET_DONE", "SECRET_PENDING"} {
		if strings.Contains(string(rawJSON), secret) {
			t.Fatalf("Overview 响应泄漏未解锁胶囊字段 %q: %s", secret, string(rawJSON))
		}
	}

	// 验证在 UTC 时区下 2026-11-28T16:30:00Z 归属 2026-11-28，从而在 [2026-11-29, 2026-12-05] 窗口外
	utcNow := time.Date(2026, 12, 5, 6, 0, 0, 0, time.UTC)
	ovUTC, err := idx.GetCalendarOverview(7, 10, 20, utcNow, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if ovUTC.PastStats.NotesLast7d != 2 {
		t.Fatalf("UTC 时区下 2026-11-28T16:30Z 应落在 7 天窗口外（期望 2 篇），实际 %d", ovUTC.PastStats.NotesLast7d)
	}
}

func TestGetDateAnalytics_EmptyCapsulesRemindersAndSorting(t *testing.T) {
	mgr := NewIndexManager(t.TempDir())
	defer mgr.Close()

	idx, err := mgr.GetUserIndex("analytics@test.local")
	if err != nil {
		t.Fatal(err)
	}

	shLoc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 12, 5, 18, 0, 0, 0, shLoc)

	// 1. 空区间测试：连续序列、peak_hour == -1、非 nil 集合、周一..周日固定顺序
	empty, err := idx.GetDateAnalytics("2026-12-01", "2026-12-05", now, shLoc)
	if err != nil {
		t.Fatalf("空区间 GetDateAnalytics 失败: %v", err)
	}
	if empty.SpanDays != 5 || len(empty.DailySeries) != 5 {
		t.Fatalf("连续日期序列长度异常: span=%d len=%d", empty.SpanDays, len(empty.DailySeries))
	}
	if empty.Summary.PeakHour != -1 || empty.Summary.AvgWordsPerNote != 0 {
		t.Fatalf("空区间 summary 异常: %+v", empty.Summary)
	}
	for _, pt := range empty.DailySeries {
		if pt.PeakHour != -1 || pt.Moods == nil || pt.TopTags == nil {
			t.Fatalf("空日点初始化异常: %+v", pt)
		}
	}
	if len(empty.WeekdayDistribution) != 7 || empty.WeekdayDistribution[0].Weekday != 1 || empty.WeekdayDistribution[0].Label != "周一" || empty.WeekdayDistribution[6].Weekday != 0 || empty.WeekdayDistribution[6].Label != "周日" {
		t.Fatalf("weekday_distribution 顺序或标签异常: %+v", empty.WeekdayDistribution)
	}
	if empty.MoodDistribution == nil || empty.TagDistribution == nil {
		t.Fatalf("空分布切片不得为 nil")
	}

	// 2. 非空多维数据 + 历史笔记跨月提醒 + 未解锁胶囊隔离 + 25 个标签验证上限 20
	manyTags := make([]string, 0, 25)
	for i := 1; i <= 25; i++ {
		manyTags = append(manyTags, fmt.Sprintf("tag_%02d", i))
	}

	notes := []*Note{
		// 区间前笔记（2026-11-20），但其待办分别在 2026-12-02（区间内）和 2026-12-08（区间外）
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:        "n_before",
				CreatedAt: "2026-11-20T09:00:00+08:00",
				UpdatedAt: "2026-11-20T09:00:00+08:00",
				Tags:      []string{"OUTSIDE_TAG"},
				Mood:      "outside_mood",
				Reminders: []Reminder{
					{ID: "r_in_comp", Title: "区间内已完成", RemindAt: "2026-12-02T10:00:00+08:00", Status: "completed"},
					{ID: "r_in_canc", Title: "区间内已取消", RemindAt: "2026-12-02T15:00:00+08:00", Status: "cancelled"},
					{ID: "r_out", Title: "区间外待办", RemindAt: "2026-12-08T10:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "区间外旧笔记内容",
		},
		// 2026-12-03 已解锁普通笔记（10点，6个非空字符，25个标签）
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:        "n_dec03",
				CreatedAt: "2026-12-03T10:15:00+08:00",
				UpdatedAt: "2026-12-03T10:15:00+08:00",
				Tags:      manyTags,
				Mood:      "focus",
				Reminders: []Reminder{
					{ID: "r_in_pend", Title: "区间内待办", RemindAt: "2026-12-04T11:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "一二三 四五六", // 6 non-space runes
		},
		// 2026-12-03 已解锁时光胶囊（21点，4个非空字符）
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:        "n_unlocked_cap",
				CreatedAt: "2026-12-03T21:00:00+08:00",
				UpdatedAt: "2026-12-03T21:00:00+08:00",
				Tags:      []string{"tag_25", "alpha"},
				Mood:      "calm",
				UnlockAt:  "2026-12-04T00:00:00+08:00",
			},
			PolishedContent: "已经解封", // 4 non-space runes
		},
		// 2026-12-05 未解锁时光胶囊（21点）：计入 notes/active_days/capsule_count/peak_hour，但字数=0，标签/心情/待办全隔离
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:        "n_locked_cap",
				CreatedAt: "2026-12-05T21:30:00+08:00",
				UpdatedAt: "2026-12-05T21:30:00+08:00",
				Tags:      []string{"SECRET_CAP_TAG"},
				Mood:      "SECRET_CAP_MOOD",
				UnlockAt:  "2026-12-20T00:00:00+08:00",
				Reminders: []Reminder{
					{ID: "r_cap_hidden", Title: "SECRET_CAP_REM", RemindAt: "2026-12-05T09:00:00+08:00", Status: "completed"},
				},
			},
			PolishedContent: "这段密文绝对不能计入字数统计里",
		},
	}
	for _, n := range notes {
		if err := idx.IndexNote(n, shLoc); err != nil {
			t.Fatal(err)
		}
	}

	res, err := idx.GetDateAnalytics("2026-12-01", "2026-12-05", now, shLoc)
	if err != nil {
		t.Fatalf("GetDateAnalytics 失败: %v", err)
	}

	// 汇总核验：3篇笔记（2026-12-03 两篇 + 2026-12-05 锁定胶囊 1篇），2个活跃天，活跃率 40.0%，日均 1.5
	// 总字数 = 6 + 4 + 0 = 10，篇均 = round(10/3) = 3
	// 待办：总 3（completed 1, pending 1, cancelled 1），履约率 33.3%，capsule_count = 2（已解锁+未解锁），peak_hour = 21（21点2篇 > 10点1篇）
	s := res.Summary
	if s.TotalNotes != 3 || s.ActiveDays != 2 || s.ActivityRate != 40.0 || s.AvgNotesPerActiveDay != 1.5 {
		t.Fatalf("summary 活跃统计异常: %+v", s)
	}
	if s.TotalWords != 10 || s.AvgWordsPerNote != 3 {
		t.Fatalf("summary 字数统计异常（未解锁胶囊应记 0 字）: %+v", s)
	}
	if s.RemindersTotal != 3 || s.RemindersCompleted != 1 || s.RemindersPending != 1 || s.RemindersCancelled != 1 || s.CompletionRate != 33.3 {
		t.Fatalf("summary 待办统计异常: %+v", s)
	}
	if s.CapsuleCount != 2 || s.PeakHour != 21 {
		t.Fatalf("summary 胶囊/时段异常: %+v", s)
	}

	// 每日明细校验：
	// 2026-12-02: notes=0, peak_hour=-1, reminders_total=2 (1 completed, 1 cancelled)
	// 2026-12-03: notes=2, words=10, top_tags 最多 5 项且 tag_25 排第一（count=2）
	// 2026-12-05: notes=1 (locked capsule), words=0, peak_hour=21, moods={}, top_tags=[], reminders=0
	byDate := map[string]DailyAnalyticsPoint{}
	for _, pt := range res.DailySeries {
		byDate[pt.Date] = pt
	}
	if byDate["2026-12-02"].NotesCount != 0 || byDate["2026-12-02"].PeakHour != -1 || byDate["2026-12-02"].RemindersTotal != 2 || byDate["2026-12-02"].RemindersCompleted != 1 || byDate["2026-12-02"].RemindersCancelled != 1 {
		t.Fatalf("2026-12-02 明细异常: %+v", byDate["2026-12-02"])
	}
	if byDate["2026-12-03"].NotesCount != 2 || byDate["2026-12-03"].WordsCount != 10 || len(byDate["2026-12-03"].TopTags) != 5 || byDate["2026-12-03"].TopTags[0].Tag != "tag_25" || byDate["2026-12-03"].TopTags[0].Count != 2 {
		t.Fatalf("2026-12-03 明细异常: %+v", byDate["2026-12-03"])
	}
	if byDate["2026-12-05"].NotesCount != 1 || byDate["2026-12-05"].WordsCount != 0 || byDate["2026-12-05"].PeakHour != 21 || len(byDate["2026-12-05"].Moods) != 0 || len(byDate["2026-12-05"].TopTags) != 0 || byDate["2026-12-05"].RemindersTotal != 0 {
		t.Fatalf("2026-12-05 未解锁胶囊隔离异常: %+v", byDate["2026-12-05"])
	}

	// tag_distribution 上限 20 项，mood_distribution 不含 SECRET_CAP_MOOD 和 outside_mood
	if len(res.TagDistribution) != 20 || res.TagDistribution[0].Tag != "tag_25" {
		t.Fatalf("tag_distribution 上限或排序异常: len=%d first=%+v", len(res.TagDistribution), res.TagDistribution[0])
	}
	if len(res.MoodDistribution) != 2 || res.MoodDistribution[0].Mood != "calm" || res.MoodDistribution[1].Mood != "focus" {
		t.Fatalf("mood_distribution 排序或隔离异常: %+v", res.MoodDistribution)
	}

	// 周几校验：2026-12-03 是周四 (idx 3), 2026-12-05 是周六 (idx 5), 2026-12-02 是周三 (idx 2, 1 completed reminder)
	if res.WeekdayDistribution[2].RemindersCompleted != 1 || res.WeekdayDistribution[3].NotesCount != 2 || res.WeekdayDistribution[3].WordsCount != 10 || res.WeekdayDistribution[5].NotesCount != 1 || res.WeekdayDistribution[5].WordsCount != 0 {
		t.Fatalf("weekday_distribution 异常: %+v", res.WeekdayDistribution)
	}

	rawJSON, _ := json.Marshal(res)
	for _, forbidden := range []string{"SECRET_CAP_TAG", "SECRET_CAP_MOOD", "OUTSIDE_TAG", "outside_mood"} {
		if strings.Contains(string(rawJSON), forbidden) {
			t.Fatalf("Analytics 泄漏不应该出现的字段 %q: %s", forbidden, string(rawJSON))
		}
	}
}

func TestBuildNotePreviewStripsMarkdownSyntax(t *testing.T) {
	note := &Note{
		PolishedContent: "### 会议行动项整理\n- [x] 完成 **概念完整性** 校验\n- 查看 [设计文档](https://example.com) 并核对 `api/v1`",
	}
	got := buildNotePreview(note, 100)
	want := "会议行动项整理 完成 概念完整性 校验 查看 设计文档 并核对 api/v1"
	if got != want {
		t.Fatalf("buildNotePreview 应剥离 Markdown 标记: got=%q want=%q", got, want)
	}
}

func TestCalendarEventsAndMultiDayReminderSpan(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, loc)
	mgr := NewIndexManager(t.TempDir())
	defer mgr.Close()

	idx, err := mgr.GetUserIndex("span@example.com")
	if err != nil {
		t.Fatal(err)
	}

	notes := []*Note{
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_span",
				CreatedAt:        "2026-12-03T09:00:00+08:00",
				UpdatedAt:        "2026-12-03T09:00:00+08:00",
				RawContent:       "大版本冲刺规划",
				ProcessingStatus: "ready",
				Tags:             []string{"项目/冲刺"},
				Mood:             "focus",
				Reminders: []Reminder{
					{
						ID:       "r_multi",
						Title:    "版本联调窗口",
						RemindAt: "2026-12-04T09:00:00+08:00",
						StartAt:  "2026-12-04T09:00:00+08:00",
						EndAt:    "2026-12-06T18:00:00+08:00",
						Status:   "pending",
					},
					{
						ID:       "r_slot",
						Title:    "架构评审会",
						RemindAt: "2026-12-05T14:00:00+08:00",
						StartAt:  "2026-12-05T14:00:00+08:00",
						EndAt:    "2026-12-05T16:30:00+08:00",
						Status:   "pending",
					},
				},
			},
			PolishedContent: "### 冲刺规划\n- 覆盖 **多日跨度** 与当日时段",
		},
		{
			NoteFrontMatter: NoteFrontMatter{
				ID:               "n_locked_evt",
				CreatedAt:        "2026-12-05T08:00:00+08:00",
				UpdatedAt:        "2026-12-05T08:00:00+08:00",
				RawContent:       "EVT_SECRET_RAW",
				ProcessingStatus: "ready",
				Tags:             []string{"EVT_SECRET_TAG"},
				UnlockAt:         "2026-12-20T00:00:00+08:00",
				Reminders: []Reminder{
					{ID: "r_secret", Title: "EVT_SECRET_TODO", RemindAt: "2026-12-05T15:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "EVT_SECRET_POLISHED",
		},
	}

	for _, n := range notes {
		if err := idx.IndexNote(n, loc); err != nil {
			t.Fatal(err)
		}
	}

	// 1. 跨天待办的中间日期（12-05）也能通过按日期查笔记命中
	queried, total, err := idx.QueryNotes(NoteFilter{Date: "2026-12-05", Page: 1, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	foundSpan := false
	for _, n := range queried {
		if n.ID == "n_span" {
			foundSpan = true
		}
	}
	if total < 2 || !foundSpan {
		t.Fatalf("跨天待办应索引中间日期 2026-12-05: total=%d foundSpan=%v", total, foundSpan)
	}

	// 2. 月度摘要应对 12-04, 12-05, 12-06 全部标记待办，且排除未解锁胶囊的 12-05 提醒（12-05 仅计数公开笔记的 2 条）
	summary, err := idx.GetCalendarSummary(2026, 12, loc)
	if err != nil {
		t.Fatal(err)
	}
	remMap := make(map[string]CalendarReminderDate)
	for _, rd := range summary.ReminderDates {
		remMap[rd.Date] = rd
	}
	for _, d := range []string{"2026-12-04", "2026-12-05", "2026-12-06"} {
		if !remMap[d].HasPending || remMap[d].Count == 0 {
			t.Fatalf("GetCalendarSummary 应覆盖跨天日期 %s: %+v", d, remMap)
		}
	}
	if remMap["2026-12-05"].Count != 2 {
		t.Fatalf("GetCalendarSummary 应排除未解封胶囊提醒（预期 12-05 Count=2），实际 %d", remMap["2026-12-05"].Count)
	}

	// 3. GetCalendarEvents 应返回重叠的跨天待办、单日时间段待办，且对未解锁胶囊严格脱敏
	evts, err := idx.GetCalendarEvents("2026-12-05", "2026-12-07", now, loc)
	if err != nil {
		t.Fatal(err)
	}
	if len(evts.Todos) != 2 {
		t.Fatalf("预期返回 2 条待办（跨天重叠 + 当日时段），实际 %d: %+v", len(evts.Todos), evts.Todos)
	}
	if evts.Todos[0].RemID != "r_multi" || !evts.Todos[0].IsMultiDay || !evts.Todos[0].IsTimeRange || evts.Todos[0].IsOverdue {
		t.Fatalf("多日待办属性或排序异常（进行中不应判逾期）: %+v", evts.Todos[0])
	}
	if evts.Todos[1].RemID != "r_slot" || evts.Todos[1].IsMultiDay || !evts.Todos[1].IsTimeRange {
		t.Fatalf("当日时间段待办属性异常: %+v", evts.Todos[1])
	}
	rawJSON, _ := json.Marshal(evts)
	for _, secret := range []string{"EVT_SECRET_RAW", "EVT_SECRET_TAG", "EVT_SECRET_TODO", "EVT_SECRET_POLISHED"} {
		if strings.Contains(string(rawJSON), secret) {
			t.Fatalf("GetCalendarEvents 泄漏未解锁胶囊字段 %q: %s", secret, string(rawJSON))
		}
	}
}
