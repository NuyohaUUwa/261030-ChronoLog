package scheduler

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/smtp"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "modernc.org/sqlite"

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

	sender := NewWebhookSender([]string{"127.0.0.1"})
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
	secretURL := "http://127.0.0.1:59998/webhook?secret=canary_webhook_token"
	for _, sender := range []*WebhookSender{
		NewWebhookSender(),
		NewWebhookSender([]string{"127.0.0.1"}),
	} {
		err := sender.Send(context.Background(), secretURL, "title", "body", "")
		if err == nil {
			t.Fatal("expected error on blocked/unreachable webhook URL")
		}
		if strings.Contains(err.Error(), "canary_webhook_token") || strings.Contains(err.Error(), "59998") {
			t.Fatalf("WebhookSender error leaked secret URL/token: %v", err)
		}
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

	if err := NewWebhookSender([]string{"127.0.0.1"}).Send(context.Background(), redirectSrv.URL, "t", "b", ""); err == nil {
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

func TestWebhookSender_SSRFDefenseAndAllowlist(t *testing.T) {
	blockedByDefault := []string{
		"http://127.0.0.1:8080/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/hook",
		"http://172.16.5.4/hook",
		"http://192.168.1.10/hook",
		"http://100.64.0.1/hook",
		"http://[::1]:8080/hook",
		"http://[::ffff:127.0.0.1]:8080/hook",
		"http://[fe80::1]/hook",
		"http://[fd00::1]/hook",
		"http://0.0.0.0:8080/hook",
		"http://localhost:8080/hook",
		"http://sub.localhost/hook",
		"http://bot.local/hook",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://redis:6379/hook",
		"http://0177.0.0.1/hook",
	}
	for _, raw := range blockedByDefault {
		if err := IsWebhookTargetAllowed(raw, nil); err == nil {
			t.Fatalf("默认空允许列表应拒绝内网/本机 Webhook 目标 %q", raw)
		}
	}

	// 常见域名在无网 DNS 不可达时应放行保存，留待拨号阶段强制校验
	offlineLookup := func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return nil, errors.New("dns unreachable")
	}
	if err := isWebhookTargetAllowedWithLookup(context.Background(), "https://hooks.example.com/chronolog", nil, offlineLookup); err != nil {
		t.Fatalf("常见域名离线 DNS 不可达时应放行至拨号阶段，实际拒绝: %v", err)
	}

	// 若 DNS 可解析到内网/回环 IP 且不在 allowlist，应立即拒绝
	privateDNSLookup := func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("10.0.0.5")}}, nil
	}
	if err := isWebhookTargetAllowedWithLookup(context.Background(), "https://rebind.example.com/hook", nil, privateDNSLookup); err == nil {
		t.Fatal("DNS 解析到受限内网 IP 时应拒绝")
	}

	// allowlist 精确主机名、host:port、IP 与 CIDR 匹配验证
	if err := IsWebhookTargetAllowed("http://bot.internal:9000/hook", []string{"bot.internal"}); err != nil {
		t.Fatalf("匹配精确主机名应放行: %v", err)
	}
	if err := IsWebhookTargetAllowed("http://10.20.30.40:8080/hook", []string{"10.20.0.0/16"}); err != nil {
		t.Fatalf("匹配 CIDR 网段应放行: %v", err)
	}
	if err := IsWebhookTargetAllowed("http://127.0.0.1:8080/hook", []string{"127.0.0.1:8080"}); err != nil {
		t.Fatalf("匹配 host:port 应放行: %v", err)
	}
	if err := IsWebhookTargetAllowed("http://127.0.0.1:9090/hook", []string{"127.0.0.1:8080"}); err == nil {
		t.Fatal("端口不匹配 host:port 规则时应拒绝")
	}

	// 真实 DialContext 拦截回环地址（仅在 allowlist 放行后可达）
	var serverHits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&serverHits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	parsedSrv, _ := url.Parse(srv.URL)
	if err := NewWebhookSender().Send(context.Background(), srv.URL, "t", "b", ""); !errors.Is(err, ErrWebhookTargetBlocked) {
		t.Fatalf("默认 WebhookSender 应阻断回环服务连接，得到: %v", err)
	}
	if atomic.LoadInt32(&serverHits) != 0 {
		t.Fatal("被阻断的请求不应触达回环服务端")
	}
	if err := NewWebhookSender([]string{parsedSrv.Host}).Send(context.Background(), srv.URL, "t", "b", ""); err != nil {
		t.Fatalf("显式配置 host:port (%s) 允许后应成功发送: %v", parsedSrv.Host, err)
	}
	if atomic.LoadInt32(&serverHits) != 1 {
		t.Fatalf("显式允许后应命中 1 次服务端，实际 %d", serverHits)
	}

	// 302 跳转至内网目标阻断测试（源主机允许，跳转目标 10.0.0.1 不跟随）
	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://10.0.0.1/secret", http.StatusFound)
	}))
	defer redirectSrv.Close()
	if err := NewWebhookSender([]string{"127.0.0.1"}).Send(context.Background(), redirectSrv.URL, "t", "b", ""); err == nil {
		t.Fatal("WebhookSender 不应跟随 302 跳转内网地址")
	}

	// DNS 重绑定防御实证：预检返回公网 IP，实际 DialContext 阶段 DNS 变为 127.0.0.1 时立即阻断，绝不拨号
	var lookupCalls int32
	var dialCalls int32
	rebindSender := NewWebhookSender()
	rebindSender.lookupIPAddr = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		call := atomic.AddInt32(&lookupCalls, 1)
		if call == 1 {
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
		}
		return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
	}
	rebindSender.dialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		atomic.AddInt32(&dialCalls, 1)
		return nil, errors.New("should not dial blocked IP")
	}
	if err := rebindSender.Send(context.Background(), "http://rebind.example.com/hook", "t", "b", ""); !errors.Is(err, ErrWebhookTargetBlocked) {
		t.Fatalf("DialContext 应阻断 DNS 重绑定到 127.0.0.1，实际得到: %v", err)
	}
	if atomic.LoadInt32(&dialCalls) != 0 {
		t.Fatalf("DNS 重绑定被阻断时不应发起底层 TCP 拨号，实际拨号次数: %d", dialCalls)
	}

	// 混合解析结果 [公网, 内网] 时任一 IP 受限即阻断
	mixedSender := NewWebhookSender()
	mixedSender.lookupIPAddr = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("169.254.169.254")}}, nil
	}
	mixedSender.dialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		atomic.AddInt32(&dialCalls, 1)
		return nil, errors.New("should not dial")
	}
	if err := mixedSender.Send(context.Background(), "http://mixed.example.com/hook", "t", "b", ""); !errors.Is(err, ErrWebhookTargetBlocked) {
		t.Fatalf("混合解析包含链路本地 IP 时应阻断，得到: %v", err)
	}
	if atomic.LoadInt32(&dialCalls) != 0 {
		t.Fatal("混合受限 IP 阻断时不应发起拨号")
	}

	// 验证放行时直接按已校验 IP 拨号而非再次传入域名（防 TOCTOU DNS 重绑定）
	var dialedAddr string
	directDialSender := NewWebhookSender()
	directDialSender.lookupIPAddr = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	}
	directDialSender.dialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		dialedAddr = addr
		c1, c2 := net.Pipe()
		go func() {
			defer c2.Close()
			buf := make([]byte, 4096)
			_, _ = c2.Read(buf)
			_, _ = c2.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok"))
		}()
		return c1, nil
	}
	if err := directDialSender.Send(context.Background(), "http://public.example.com/hook", "t", "b", ""); err != nil {
		t.Fatalf("公网已校验 IP 直接拨号应成功: %v", err)
	}
	if dialedAddr != "93.184.216.34:80" {
		t.Fatalf("DialContext 应直接拨号已校验 IP 93.184.216.34:80 防 DNS 重绑定，实际拨号: %q", dialedAddr)
	}
}

func TestResolveUserChannelAndTarget_LegacyInheritNtfy(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "accounts.db")

	// 模拟旧版无 notify_channel 列的数据库
	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE users (
			email TEXT PRIMARY KEY COLLATE NOCASE,
			password_hash TEXT NOT NULL,
			ntfy_topic TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		INSERT INTO users (email, password_hash, ntfy_topic, created_at, updated_at)
		VALUES ('legacy_ntfy@test.local', 'hash_1', 'my_ntfy_topic', '2026-11-01T10:00:00Z', '2026-11-01T10:00:00Z');
	`)
	if err != nil {
		legacyDB.Close()
		t.Fatal(err)
	}
	legacyDB.Close()

	store, err := storage.NewAccountStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	legacyUser, err := store.GetUserByEmail("legacy_ntfy@test.local")
	if err != nil {
		t.Fatal(err)
	}
	if legacyUser.NotifyChannel != "" {
		t.Fatalf("旧库迁移后 notify_channel 应保持为空以继承服务端配置，得到 %q", legacyUser.NotifyChannel)
	}

	// 服务端全局配置为 ntfy 时，应继承 ntfy 而不是误用 bark
	ch, target := ResolveUserChannelAndTarget(legacyUser, "ntfy")
	if ch != "ntfy" || target != "my_ntfy_topic" {
		t.Fatalf("继承服务端 ntfy 失败: channel=%q target=%q", ch, target)
	}

	// 新注册用户同样继承服务端默认渠道
	newUser, err := store.CreateUser("new_ntfy@test.local", "hash_2", "new_ntfy_topic")
	if err != nil {
		t.Fatal(err)
	}
	chNew, targetNew := ResolveUserChannelAndTarget(newUser, "ntfy")
	if chNew != "ntfy" || targetNew != "new_ntfy_topic" {
		t.Fatalf("新用户继承服务端 ntfy 失败: channel=%q target=%q", chNew, targetNew)
	}

	// 用户显式选择 bark 时应覆盖服务端默认 ntfy
	if err := store.UpdateUserSettings("legacy_ntfy@test.local", "bark_dev_key", "bark", "", "", "Asia/Shanghai"); err != nil {
		t.Fatal(err)
	}
	customUser, err := store.GetUserByEmail("legacy_ntfy@test.local")
	if err != nil {
		t.Fatal(err)
	}
	chCustom, targetCustom := ResolveUserChannelAndTarget(customUser, "ntfy")
	if chCustom != "bark" || targetCustom != "bark_dev_key" {
		t.Fatalf("显式配置 bark 应覆盖默认 ntfy: channel=%q target=%q", chCustom, targetCustom)
	}
}

func startHungTCPServer(t *testing.T) (port int, closeFn func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stopCh := make(chan struct{})
	go func() {
		for {
			conn, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				<-stopCh
			}(conn)
		}
	}()
	tcpAddr := ln.Addr().(*net.TCPAddr)
	return tcpAddr.Port, func() {
		close(stopCh)
		_ = ln.Close()
	}
}

func TestEmailSender_HungSMTPServerRespectsContextTimeout(t *testing.T) {
	port, closeSrv := startHungTCPServer(t)
	defer closeSrv()

	sender := NewEmailSender("127.0.0.1", port, "", "", "noreply@test.local", false)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := sender.Send(ctx, "dest@test.local", "超时测试", "卡死 SMTP 应快速中断", "")
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("卡死 SMTP 超时后应返回 context.DeadlineExceeded，实际: %v", err)
	}
	if elapsed > 1200*time.Millisecond {
		t.Fatalf("卡死 SMTP 未在短超时下快速返回，耗时: %v", elapsed)
	}
}

func TestEmailSender_RealTCPSMTPDelivery(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	var receivedData strings.Builder
	doneSrv := make(chan struct{})
	go func() {
		defer close(doneSrv)
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("220 mock.smtp.local ESMTP\r\n"))
		reader := bufio.NewReader(conn)
		inData := false
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					_, _ = conn.Write([]byte("250 OK queued\r\n"))
					continue
				}
				receivedData.WriteString(line)
				continue
			}
			upper := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(upper, "EHLO") || strings.HasPrefix(upper, "HELO"):
				_, _ = conn.Write([]byte("250-mock.smtp.local\r\n250 AUTH PLAIN\r\n"))
			case strings.HasPrefix(upper, "AUTH "):
				_, _ = conn.Write([]byte("235 Authentication successful\r\n"))
			case strings.HasPrefix(upper, "MAIL FROM:"):
				_, _ = conn.Write([]byte("250 OK\r\n"))
			case strings.HasPrefix(upper, "RCPT TO:"):
				_, _ = conn.Write([]byte("250 OK\r\n"))
			case upper == "DATA":
				inData = true
				_, _ = conn.Write([]byte("354 Start mail input\r\n"))
			case upper == "QUIT":
				_, _ = conn.Write([]byte("221 Bye\r\n"))
				return
			default:
				_, _ = conn.Write([]byte("250 OK\r\n"))
			}
		}
	}()

	port := ln.Addr().(*net.TCPAddr).Port
	sender := NewEmailSender("127.0.0.1", port, "smtpuser", "smtppass", "noreply@test.local", false)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sender.Send(ctx, "dest@test.local", "真实TCP投递", "测试邮件内容", "https://chronolog.uufang.space/?note_id=123"); err != nil {
		t.Fatalf("真实 TCP SMTP 投递失败: %v", err)
	}
	<-doneSrv

	raw := receivedData.String()
	if !strings.Contains(raw, "From: noreply@test.local") || !strings.Contains(raw, "To: dest@test.local") || !strings.Contains(raw, "测试邮件内容") {
		t.Fatalf("Mock SMTP 服务端收到的邮件报文不完整: %s", raw)
	}
}

func TestScheduler_StopCancelsHungSMTP(t *testing.T) {
	port, closeSrv := startHungTCPServer(t)
	defer closeSrv()

	tempDir := t.TempDir()
	accountStore, err := storage.NewAccountStore(filepath.Join(tempDir, "accounts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer accountStore.Close()

	email := "hung_smtp@test.local"
	if _, err := accountStore.CreateUser(email, "hash", "topic_x"); err != nil {
		t.Fatal(err)
	}
	if err := accountStore.UpdateUserSettings(email, "topic_x", "email", "", "dest@test.local", "Asia/Shanghai"); err != nil {
		t.Fatal(err)
	}

	mdStore := storage.NewMarkdownStore(tempDir)
	indexMgr := storage.NewIndexManager(tempDir)
	defer indexMgr.Close()
	loc, _ := time.LoadLocation("Asia/Shanghai")

	note, err := mdStore.SaveNoteRaw(email, "挂起 SMTP 中断测试", loc)
	if err != nil {
		t.Fatal(err)
	}
	pastTime := time.Now().In(loc).Add(-1 * time.Minute).Format(time.RFC3339)
	if _, err := mdStore.MutateNoteAtomic(email, note.ID, func(n *storage.Note) error {
		n.Reminders = []storage.Reminder{{
			ID:                 "rem_hung_1",
			Title:              "阻塞提醒",
			RemindAt:           pastTime,
			Status:             "pending",
			NotificationStatus: "pending",
		}}
		return nil
	}, loc); err != nil {
		t.Fatal(err)
	}

	// 使用带阻塞通知信号的可观测包装，确认调度协程已进入 SMTP 连接后再调用 Stop()
	inFlight := make(chan struct{})
	smtpSender := NewEmailSender("127.0.0.1", port, "", "", "noreply@test.local", false)
	wrappedSender := NotificationSenderFunc(func(ctx context.Context, topic, title, body, clickURL string) error {
		close(inFlight)
		return smtpSender.Send(ctx, topic, title, body, clickURL)
	})

	dispatcher := NewDispatcher("remote", "email", map[string]NotificationSender{
		"email": wrappedSender,
	})
	sched := NewScheduler(tempDir, "https://test.local", mdStore, indexMgr, accountStore, nil, loc, time.Minute)
	sched.SetDispatcher(dispatcher)
	sched.Start()

	<-inFlight
	// 稍等片刻让 DialContext 连上挂起服务端并阻塞在 SMTP 读握手
	time.Sleep(40 * time.Millisecond)

	stopStart := time.Now()
	sched.Stop()
	stopElapsed := time.Since(stopStart)

	if stopElapsed > 1200*time.Millisecond {
		t.Fatalf("Scheduler.Stop() 应立即中断挂起的 SMTP 连接而非等待 10s 超时，实际耗时: %v", stopElapsed)
	}
}

type NotificationSenderFunc func(ctx context.Context, topic, title, body, clickURL string) error

func (f NotificationSenderFunc) Send(ctx context.Context, topic, title, body, clickURL string) error {
	return f(ctx, topic, title, body, clickURL)
}
