package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"chronolog/server/internal/storage"
)

func TestBarkSender(t *testing.T) {
	var received barkPayload
	var authHeader string
	var path string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		authHeader = r.Header.Get("Content-Type")
		_ = authHeader
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"message":"success"}`))
	}))
	defer srv.Close()

	sender := NewBarkSender(srv.URL)
	err := sender.Send(context.Background(), "my_device_key", "测试标题", "测试内容", "https://chronolog.uufang.space/?note_id=123")
	if err != nil {
		t.Fatalf("BarkSender.Send failed: %v", err)
	}

	if path != "/my_device_key" {
		t.Errorf("expected path /my_device_key, got %s", path)
	}
	if received.Title != "测试标题" || received.Body != "测试内容" || received.URL != "https://chronolog.uufang.space/?note_id=123" || received.Group != "ChronoLog" {
		t.Errorf("unexpected payload: %+v", received)
	}
}

func TestBarkSender_SanitizedErrorOnFailure(t *testing.T) {
	// 指向一个无响应端口以模拟网络故障，验证绝不泄露 secretKey (R3-01)
	sender := NewBarkSender("http://127.0.0.1:59999")
	secretKey := "super_secret_device_canary_key"
	err := sender.Send(context.Background(), secretKey, "title", "body", "")
	if err == nil {
		t.Fatal("expected error on connection failure, got nil")
	}
	if strings.Contains(err.Error(), secretKey) {
		t.Fatalf("BarkSender error leaked secret device key: %v", err)
	}
}

type spySender struct {
	callCount int32
	shouldErr bool
}

func (s *spySender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	atomic.AddInt32(&s.callCount, 1)
	if s.shouldErr {
		return fmt.Errorf("mock send error")
	}
	return nil
}

func TestScheduler_DispatchAndCancelledIgnored(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "chronolog-scheduler-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	accountDBPath := filepath.Join(tempDir, "accounts.db")
	accountStore, err := storage.NewAccountStore(accountDBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer accountStore.Close()

	email := "test@example.com"
	_, err = accountStore.CreateUser(email, "hash", "topic_123")
	if err != nil {
		t.Fatal(err)
	}

	mdStore := storage.NewMarkdownStore(tempDir)
	indexMgr := storage.NewIndexManager(tempDir)
	defer indexMgr.Close()

	loc := time.FixedZone("CST", 8*3600)

	// 创建带到期待办的笔记
	note, err := mdStore.SaveNoteRaw(email, "明天上午买牛奶", loc)
	if err != nil {
		t.Fatal(err)
	}

	// 注入两条待办：一条 pending（已到期），一条 cancelled（已取消）
	pastTime := time.Now().In(loc).Add(-1 * time.Minute).Format(time.RFC3339)
	_, err = mdStore.MutateNoteAtomic(email, note.ID, func(n *storage.Note) error {
		n.Reminders = []storage.Reminder{
			{
				ID:                 "rem_pending",
				Title:              "买牛奶",
				RemindAt:           pastTime,
				Status:             "pending",
				NotificationStatus: "pending",
			},
			{
				ID:                 "rem_cancelled",
				Title:              "已取消的任务",
				RemindAt:           pastTime,
				Status:             "cancelled",
				NotificationStatus: "pending",
			},
		}
		return nil
	}, loc)
	if err != nil {
		t.Fatal(err)
	}

	spy := &spySender{}
	sched := NewScheduler(tempDir, "https://test.local", mdStore, indexMgr, accountStore, spy, loc, 1*time.Minute)

	// 执行一次检查与派发
	sched.checkAndDispatch()

	// 验证：只有 rem_pending 被发送，rem_cancelled 绝不发送 (callCount 应为 1)
	if count := atomic.LoadInt32(&spy.callCount); count != 1 {
		t.Fatalf("expected 1 send call, got %d", count)
	}

	// 检查落盘状态：rem_pending 变为 sent
	updated, err := mdStore.ReadNote(email, note.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range updated.Reminders {
		if r.ID == "rem_pending" && r.NotificationStatus != "sent" {
			t.Fatalf("rem_pending should be sent, got %s", r.NotificationStatus)
		}
	}

	// 再次执行派发：因为近期已发送且状态为 sent，callCount 应该依然是 1
	sched.checkAndDispatch()
	if count := atomic.LoadInt32(&spy.callCount); count != 1 {
		t.Fatalf("expected call count to remain 1, got %d", count)
	}
}

func TestWebhookSender(t *testing.T) {
	var received webhookPayload
	var contentType string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	sender := NewWebhookSender()
	clickURL := "https://chronolog.uufang.space/?note_id=note_1"
	if err := sender.Send(context.Background(), srv.URL+"/hook?token=abc", "提醒标题", "记得喝水", clickURL); err != nil {
		t.Fatalf("WebhookSender.Send failed: %v", err)
	}

	if !strings.Contains(contentType, "application/json") {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}
	if received.Event != "reminder" || received.Title != "提醒标题" || received.Body != "记得喝水" || received.URL != clickURL {
		t.Fatalf("unexpected webhook payload fields: %+v", received)
	}
	if received.MsgType != "text" || !strings.Contains(received.Text, "记得喝水") || !strings.Contains(received.Content["text"], "提醒标题") {
		t.Fatalf("expected text/msg_type/content.text in webhook payload, got %+v", received)
	}
}

func TestWebhookSender_SanitizedErrorOnFailure(t *testing.T) {
	sender := NewWebhookSender()
	secretURL := "http://127.0.0.1:59998/webhook?secret=canary_webhook_token"
	err := sender.Send(context.Background(), secretURL, "title", "body", "")
	if err == nil {
		t.Fatal("expected error on unreachable webhook URL")
	}
	if strings.Contains(err.Error(), "canary_webhook_token") || strings.Contains(err.Error(), "59998") {
		t.Fatalf("WebhookSender error leaked secret URL/token: %v", err)
	}
}

func TestSenders_RejectRedirectsAndInvalidWebhookURL(t *testing.T) {
	redirectTargetHits := int32(0)
	targetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&redirectTargetHits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer targetSrv.Close()

	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, targetSrv.URL, http.StatusFound)
	}))
	defer redirectSrv.Close()

	if err := NewWebhookSender().Send(context.Background(), redirectSrv.URL, "t", "b", ""); err == nil {
		t.Fatal("WebhookSender 不应跟随 302 重定向")
	}
	if err := NewBarkSender(redirectSrv.URL).Send(context.Background(), "key", "t", "b", ""); err == nil {
		t.Fatal("BarkSender 不应跟随 302 重定向")
	}
	if err := NewNtfySender(redirectSrv.URL).Send(context.Background(), "topic", "t", "b", ""); err == nil {
		t.Fatal("NtfySender 不应跟随 302 重定向")
	}
	if got := atomic.LoadInt32(&redirectTargetHits); got != 0 {
		t.Fatalf("重定向目标不应被访问，实际访问次数: %d", got)
	}

	for _, badURL := range []string{"http://:8080/hook", "http://user:pass@example.com/hook", "ftp://example.com/hook"} {
		if err := NewWebhookSender().Send(context.Background(), badURL, "t", "b", ""); err == nil {
			t.Fatalf("WebhookSender 应拒绝非法地址 %q", badURL)
		}
	}
}

func TestEmailSender_MockAndUnconfiguredSMTP(t *testing.T) {
	called := 0
	mockSender := NewEmailSender("smtp.example.com", 587, "u", "p", "from@example.com", true)
	mockSender.sendMail = func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		called++
		return nil
	}
	if err := mockSender.Send(context.Background(), "to@example.com", "标题", "正文", "https://chronolog.uufang.space/?note_id=1"); err != nil {
		t.Fatalf("mock EmailSender failed: %v", err)
	}
	if called != 0 {
		t.Fatalf("mock mode should not invoke sendMail, got %d", called)
	}

	unconfigured := NewEmailSender("", 587, "", "", "", false)
	unconfigured.sendMail = func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		called++
		return nil
	}
	if err := unconfigured.Send(context.Background(), "to@example.com", "标题", "正文", ""); err != nil {
		t.Fatalf("unconfigured EmailSender should log and succeed, got: %v", err)
	}
	if called != 0 {
		t.Fatalf("unconfigured SMTP host should not invoke sendMail, got %d", called)
	}
}

func TestEmailSender_SMTPDispatchAndSanitizedError(t *testing.T) {
	var gotAddr, gotFrom string
	var gotTo []string
	var gotMsg string

	sender := NewEmailSender("smtp.test.local", 587, "user@test.local", "secret-pass", "noreply@test.local", false)
	sender.sendMail = func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		gotAddr = addr
		gotFrom = from
		gotTo = to
		gotMsg = string(msg)
		return nil
	}

	if err := sender.Send(context.Background(), "dest@test.local", "ChronoLog 提醒", "提交周报", "https://chronolog.uufang.space/?note_id=9"); err != nil {
		t.Fatalf("EmailSender.Send failed: %v", err)
	}
	if gotAddr != "smtp.test.local:587" || gotFrom != "noreply@test.local" || len(gotTo) != 1 || gotTo[0] != "dest@test.local" {
		t.Fatalf("unexpected SMTP args: addr=%s from=%s to=%v", gotAddr, gotFrom, gotTo)
	}
	if !strings.Contains(gotMsg, "提交周报") || !strings.Contains(gotMsg, "note_id=9") {
		t.Fatalf("unexpected SMTP message content: %s", gotMsg)
	}

	// 错误脱敏校验
	sender.sendMail = func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		return errors.New("535 auth failed for user@test.local secret-pass")
	}
	err := sender.Send(context.Background(), "dest@test.local", "ChronoLog 提醒", "提交周报", "")
	if err == nil {
		t.Fatal("expected error when sendMail fails")
	}
	if strings.Contains(err.Error(), "secret-pass") || strings.Contains(err.Error(), "user@test.local") {
		t.Fatalf("EmailSender error leaked sensitive SMTP info: %v", err)
	}
}

type channelSpySender struct {
	calls int32
	last  struct {
		topic string
		title string
		body  string
	}
}

func (c *channelSpySender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	atomic.AddInt32(&c.calls, 1)
	c.last.topic = topic
	c.last.title = title
	c.last.body = body
	return nil
}

func TestScheduler_MultiChannelDispatch(t *testing.T) {
	tempDir := t.TempDir()
	accountStore, err := storage.NewAccountStore(filepath.Join(tempDir, "accounts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer accountStore.Close()

	mdStore := storage.NewMarkdownStore(tempDir)
	indexMgr := storage.NewIndexManager(tempDir)
	defer indexMgr.Close()
	loc, _ := time.LoadLocation("Asia/Shanghai")

	pastTime := time.Now().In(loc).Add(-2 * time.Minute).Format(time.RFC3339)
	users := []struct {
		email   string
		channel string
		topic   string
		webhook string
		nEmail  string
		wantTop string
	}{
		{"u_bark@test.local", "bark", "bark_key_1", "", "", "bark_key_1"},
		{"u_ntfy@test.local", "ntfy", "ntfy_topic_2", "", "", "ntfy_topic_2"},
		{"u_hook@test.local", "webhook", "unused", "https://hook.test/abc", "", "https://hook.test/abc"},
		{"u_mail@test.local", "email", "unused", "", "notify_target@test.local", "notify_target@test.local"},
	}

	for _, tc := range users {
		if _, err := accountStore.CreateUser(tc.email, "hash", tc.topic); err != nil {
			t.Fatal(err)
		}
		if err := accountStore.UpdateUserSettings(tc.email, tc.topic, tc.channel, tc.webhook, tc.nEmail, "Asia/Shanghai"); err != nil {
			t.Fatal(err)
		}
		n, err := mdStore.SaveNoteRaw(tc.email, "测试 "+tc.channel, loc)
		if err != nil {
			t.Fatal(err)
		}
		_, err = mdStore.MutateNoteAtomic(tc.email, n.ID, func(note *storage.Note) error {
			note.Reminders = []storage.Reminder{{
				ID:                 "rem_" + tc.channel,
				Title:              "提醒_" + tc.channel,
				RemindAt:           pastTime,
				Status:             "pending",
				NotificationStatus: "pending",
			}}
			return nil
		}, loc)
		if err != nil {
			t.Fatal(err)
		}
	}

	spies := map[string]*channelSpySender{
		"bark":    {},
		"ntfy":    {},
		"webhook": {},
		"email":   {},
	}
	dispatcher := NewDispatcher("remote", "bark", map[string]NotificationSender{
		"bark":    spies["bark"],
		"ntfy":    spies["ntfy"],
		"webhook": spies["webhook"],
		"email":   spies["email"],
	})

	sched := NewScheduler(tempDir, "https://test.local", mdStore, indexMgr, accountStore, nil, loc, time.Minute)
	sched.SetDispatcher(dispatcher)
	sched.checkAndDispatch()

	for _, tc := range users {
		spy := spies[tc.channel]
		if got := atomic.LoadInt32(&spy.calls); got != 1 {
			t.Fatalf("channel %s expected 1 call, got %d", tc.channel, got)
		}
		if spy.last.topic != tc.wantTop {
			t.Fatalf("channel %s expected target %q, got %q", tc.channel, tc.wantTop, spy.last.topic)
		}
	}
}

func TestScheduler_RetryLimitStopsAfterThreeFailures(t *testing.T) {
	tempDir := t.TempDir()
	accountStore, err := storage.NewAccountStore(filepath.Join(tempDir, "accounts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer accountStore.Close()

	email := "retry@test.local"
	if _, err := accountStore.CreateUser(email, "hash", "topic_retry"); err != nil {
		t.Fatal(err)
	}

	mdStore := storage.NewMarkdownStore(tempDir)
	indexMgr := storage.NewIndexManager(tempDir)
	defer indexMgr.Close()
	loc := time.FixedZone("CST", 8*3600)

	note, err := mdStore.SaveNoteRaw(email, "重试上限测试", loc)
	if err != nil {
		t.Fatal(err)
	}
	pastTime := time.Now().In(loc).Add(-2 * time.Minute).Format(time.RFC3339)
	_, err = mdStore.MutateNoteAtomic(email, note.ID, func(n *storage.Note) error {
		n.Reminders = []storage.Reminder{{
			ID:                 "rem_retry",
			Title:              "失败重试待办",
			RemindAt:           pastTime,
			Status:             "pending",
			NotificationStatus: "pending",
		}}
		return nil
	}, loc)
	if err != nil {
		t.Fatal(err)
	}

	spy := &spySender{shouldErr: true}
	sched := NewScheduler(tempDir, "https://test.local", mdStore, indexMgr, accountStore, spy, loc, time.Minute)

	for i := 0; i < 5; i++ {
		sched.checkAndDispatch()
	}

	if got := atomic.LoadInt32(&spy.callCount); got != 3 {
		t.Fatalf("失败重试上限应严格限制为 3 次，实际派发次数: %d", got)
	}

	updated, err := mdStore.ReadNote(email, note.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Reminders) != 1 || updated.Reminders[0].NotificationStatus != "failed" || updated.Reminders[0].NotificationRetries != 3 {
		t.Fatalf("期望状态为 failed 且 retries=3，实际: %+v", updated.Reminders)
	}
}

func TestScheduler_SentCacheDeduplicationWhenPersistFails(t *testing.T) {
	tempDir := t.TempDir()
	accountStore, err := storage.NewAccountStore(filepath.Join(tempDir, "accounts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer accountStore.Close()

	email := "cache@test.local"
	if _, err := accountStore.CreateUser(email, "hash", "topic_cache"); err != nil {
		t.Fatal(err)
	}

	mdStore := storage.NewMarkdownStore(tempDir)
	indexMgr := storage.NewIndexManager(tempDir)
	defer indexMgr.Close()
	loc := time.FixedZone("CST", 8*3600)

	note, err := mdStore.SaveNoteRaw(email, "防重缓存测试", loc)
	if err != nil {
		t.Fatal(err)
	}
	pastTime := time.Now().In(loc).Add(-2 * time.Minute).Format(time.RFC3339)
	_, err = mdStore.MutateNoteAtomic(email, note.ID, func(n *storage.Note) error {
		n.Reminders = []storage.Reminder{{
			ID:                 "rem_cache_1",
			Title:              "防重提醒",
			RemindAt:           pastTime,
			Status:             "pending",
			NotificationStatus: "pending",
		}}
		return nil
	}, loc)
	if err != nil {
		t.Fatal(err)
	}

	spy := &spySender{}
	sched := NewScheduler(tempDir, "https://test.local", mdStore, indexMgr, accountStore, spy, loc, time.Minute)

	// 1. 首次派发成功并写入 sentCache
	sched.checkAndDispatch()
	if got := atomic.LoadInt32(&spy.callCount); got != 1 {
		t.Fatalf("expected 1 call, got %d", got)
	}

	// 2. 模拟首次落盘失败：将磁盘上的通知状态回退为 pending
	_, err = mdStore.MutateNoteAtomic(email, note.ID, func(n *storage.Note) error {
		n.Reminders[0].NotificationStatus = "pending"
		return nil
	}, loc)
	if err != nil {
		t.Fatal(err)
	}

	// 3. 10 分钟窗口内再次调度：应由 sentCache 拦截不再重复发送，同时自动补写 sent 状态
	sched.checkAndDispatch()
	if got := atomic.LoadInt32(&spy.callCount); got != 1 {
		t.Fatalf("sentCache 应在 10 分钟内拦截重复推送，期望 callCount=1，实际=%d", got)
	}

	repaired, err := mdStore.ReadNote(email, note.ID)
	if err != nil {
		t.Fatal(err)
	}
	if repaired.Reminders[0].NotificationStatus != "sent" {
		t.Fatalf("期望 sentCache 拦截后补写状态为 sent，实际: %s", repaired.Reminders[0].NotificationStatus)
	}
}
