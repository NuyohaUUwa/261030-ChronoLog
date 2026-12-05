package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestReviewStore_CRUDAndSorting(t *testing.T) {
	tempDir := t.TempDir()
	store := NewReviewStore(tempDir)
	email := "alice@example.com"

	// 1. 空目录返回空切片而非 nil
	initial, err := store.ListReviews(email)
	if err != nil {
		t.Fatalf("ListReviews 空目录失败: %v", err)
	}
	if initial == nil || len(initial) != 0 {
		t.Fatalf("预期返回空切片, 实际: %#v", initial)
	}

	// 2. GenerateReviewID 格式与唯一性
	t0 := time.Date(2026, 12, 4, 15, 30, 45, 0, time.FixedZone("CST", 8*3600))
	id1 := GenerateReviewID(t0)
	id2 := store.GenerateReviewID(t0.Add(time.Second))
	if !strings.HasPrefix(id1, "rev_20261204_153045_") || len(id1) != len("rev_20261204_153045_abcd") {
		t.Fatalf("GenerateReviewID 格式异常: %s", id1)
	}
	if id1 == id2 {
		t.Fatalf("连续生成的 ReviewID 不应相同: %s", id1)
	}

	// 3. 保存含水平分隔线 --- 与多行内容的两份复盘
	revOld := &Review{
		ReviewFrontMatter: ReviewFrontMatter{
			ID:                 id1,
			Title:              "工作周报 · 2026-11-28 ~ 2026-12-04",
			Template:           "weekly_report",
			StartDate:          "2026-11-28",
			EndDate:            "2026-12-04",
			Tag:                "工作/项目",
			CustomPrompt:       "重点突出交付里程碑",
			NoteCount:          5,
			TodoCompletedCount: 3,
			TodoPendingCount:   2,
			CreatedAt:          "2026-12-04T10:00:00+08:00",
			UpdatedAt:          "2026-12-04T10:00:00+08:00",
		},
		Content: "## 核心进展\n- 完成后端接口开发\n\n---\n\n## 下周重点\n- 推进联调",
	}
	revNew := &Review{
		ReviewFrontMatter: ReviewFrontMatter{
			ID:                 id2,
			Title:              "每日总结 · 2026-12-04",
			Template:           "daily_summary",
			StartDate:          "2026-12-04",
			EndDate:            "2026-12-04",
			NoteCount:          2,
			TodoCompletedCount: 1,
			TodoPendingCount:   0,
			CreatedAt:          "2026-12-04T18:00:00+08:00",
			UpdatedAt:          "2026-12-04T18:00:00+08:00",
		},
		Content: "## 今日脉络\n- 整理复盘存储模块",
	}

	if err := store.SaveReview(email, revOld); err != nil {
		t.Fatalf("SaveReview revOld 失败: %v", err)
	}
	if err := store.SaveReview(email, revNew); err != nil {
		t.Fatalf("SaveReview revNew 失败: %v", err)
	}

	// 确认物理文件路径落在 users/<safeEmail>/reviews/<id>.md 且为 LF 换行
	expectedPath := filepath.Join(tempDir, "users", email, "reviews", id1+".md")
	rawBytes, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("未在预期路径找到复盘文件 %s: %v", expectedPath, err)
	}
	if strings.Contains(string(rawBytes), "\r\n") {
		t.Fatalf("复盘文件应使用 LF 换行")
	}

	// 4. GetReview 精确还原 FrontMatter 与带 --- 分隔线的正文
	got, err := store.GetReview(email, id1)
	if err != nil {
		t.Fatalf("GetReview 失败: %v", err)
	}
	if got.Title != revOld.Title || got.Template != revOld.Template || got.Tag != revOld.Tag || got.CustomPrompt != revOld.CustomPrompt || got.NoteCount != 5 || got.TodoCompletedCount != 3 || got.TodoPendingCount != 2 {
		t.Fatalf("FrontMatter 还原不一致: %+v", got.ReviewFrontMatter)
	}
	if got.Content != revOld.Content {
		t.Fatalf("正文还原不一致:\ngot:  %q\nwant: %q", got.Content, revOld.Content)
	}

	// 5. ListReviews 按 CreatedAt 降序排列
	list, err := store.ListReviews(email)
	if err != nil {
		t.Fatalf("ListReviews 失败: %v", err)
	}
	if len(list) != 2 || list[0].ID != id2 || list[1].ID != id1 {
		t.Fatalf("ListReviews 排序异常: got [%s, %s], want [%s, %s]", list[0].ID, list[1].ID, id2, id1)
	}

	// 6. MutateReviewAtomic 原子修改
	mutated, err := store.MutateReviewAtomic(email, id1, func(r *Review) error {
		r.Title = "自定义周报标题"
		r.Content = "## 更新后的周报正文"
		r.UpdatedAt = "2026-12-04T20:00:00+08:00"
		return nil
	})
	if err != nil {
		t.Fatalf("MutateReviewAtomic 失败: %v", err)
	}
	if mutated.Title != "自定义周报标题" || mutated.Content != "## 更新后的周报正文" {
		t.Fatalf("MutateReviewAtomic 返回异常: %+v", mutated)
	}

	// 7. 用户隔离：另一个用户看不到 Alice 的复盘
	if _, err := store.GetReview("bob@example.com", id1); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("跨用户读取应返回 ErrReviewNotFound, 得到: %v", err)
	}
	if err := store.DeleteReview("bob@example.com", id1); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("跨用户删除应返回 ErrReviewNotFound, 得到: %v", err)
	}

	// 8. DeleteReview 与不存在校验
	if err := store.DeleteReview(email, id1); err != nil {
		t.Fatalf("DeleteReview 失败: %v", err)
	}
	if _, err := store.GetReview(email, id1); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("删除后读取应返回 ErrReviewNotFound, 得到: %v", err)
	}
	if err := store.DeleteReview(email, id1); !errors.Is(err, ErrReviewNotFound) {
		t.Fatalf("重复删除应返回 ErrReviewNotFound, 得到: %v", err)
	}
}

func TestReviewStore_PathTraversalAndConcurrency(t *testing.T) {
	store := NewReviewStore(t.TempDir())

	badIDs := []string{"", "../secret", "..\\secret", "sub/rev_1", "rev.md", "rev 1"}
	for _, bad := range badIDs {
		if _, err := store.GetReview("alice@example.com", bad); !errors.Is(err, ErrInvalidReviewID) {
			t.Errorf("非法 reviewID %q 应被拒绝, 得到: %v", bad, err)
		}
	}
	for _, badEmail := range []string{"", "../other", "a/b@test.com", "a\\b@test.com"} {
		if _, err := store.ListReviews(badEmail); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("非法 email %q 应被拒绝, 得到: %v", badEmail, err)
		}
	}

	// 并发写入与列表读取无数据竞争
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			rev := &Review{
				ReviewFrontMatter: ReviewFrontMatter{
					ID:        fmt.Sprintf("rev_20261204_1200%02d_abcd", idx),
					Title:     fmt.Sprintf("复盘 %d", idx),
					Template:  "daily_summary",
					StartDate: "2026-12-04",
					EndDate:   "2026-12-04",
					CreatedAt: fmt.Sprintf("2026-12-04T12:00:%02d+08:00", idx),
					UpdatedAt: fmt.Sprintf("2026-12-04T12:00:%02d+08:00", idx),
				},
				Content: fmt.Sprintf("并发内容 %d", idx),
			}
			if err := store.SaveReview("concurrent@example.com", rev); err != nil {
				t.Errorf("并发 SaveReview %d 失败: %v", idx, err)
			}
			if _, err := store.ListReviews("concurrent@example.com"); err != nil {
				t.Errorf("并发 ListReviews %d 失败: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	all, err := store.ListReviews("concurrent@example.com")
	if err != nil {
		t.Fatalf("并发后 ListReviews 失败: %v", err)
	}
	if len(all) != 12 {
		t.Fatalf("预期保存 12 份复盘, 实际: %d", len(all))
	}
	if all[0].ID != "rev_20261204_120011_abcd" || all[11].ID != "rev_20261204_120000_abcd" {
		t.Fatalf("并发写入后排序异常: first=%s last=%s", all[0].ID, all[11].ID)
	}
}
