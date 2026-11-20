package scheduler

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/smtp"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"chronolog/server/internal/config"
	"chronolog/server/internal/storage"
)

type NotificationSender interface {
	Send(ctx context.Context, topic, title, body, clickURL string) error
}

type MockSender struct{}

func (m *MockSender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	// 脱敏日志：严禁在控制台打印用户提醒正文及设备密钥/主题 (PT-07, R3-01)
	log.Printf("[Mock Notification] 标题: %s | 点击链接: %s", title, clickURL)
	return nil
}

func newNoRedirectHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
	}
}

type BarkSender struct {
	serverURL  string
	httpClient *http.Client
}

func NewBarkSender(serverURL string) *BarkSender {
	if serverURL == "" {
		serverURL = "https://api.day.app"
	}
	return &BarkSender{
		serverURL:  strings.TrimSuffix(serverURL, "/"),
		httpClient: newNoRedirectHTTPClient(),
	}
}

type barkPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url,omitempty"`
	Group string `json:"group,omitempty"`
}

func (b *BarkSender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	deviceKey := strings.TrimSpace(topic)
	if deviceKey == "" {
		return errors.New("bark device key 不能为空")
	}
	targetURL := fmt.Sprintf("%s/%s", b.serverURL, deviceKey)
	payload := barkPayload{
		Title: title,
		Body:  body,
		URL:   clickURL,
		Group: "ChronoLog",
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(data))
	if err != nil {
		return errors.New("构造 bark 请求失败")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := b.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// 脱敏：绝不直接向上层暴露包含 device_key 的底层 URL 请求错误 (R3-01)
		return errors.New("bark 请求失败 (网络连接异常或请求超时)")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bark 返回非成功状态码: %d", resp.StatusCode)
	}
	return nil
}

type NtfySender struct {
	serverURL  string
	httpClient *http.Client
}

func NewNtfySender(serverURL string) *NtfySender {
	if serverURL == "" {
		serverURL = "https://ntfy.sh"
	}
	return &NtfySender{
		serverURL:  strings.TrimSuffix(serverURL, "/"),
		httpClient: newNoRedirectHTTPClient(),
	}
}

func (n *NtfySender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	cleanTopic := strings.TrimSpace(topic)
	if cleanTopic == "" {
		return errors.New("ntfy topic 不能为空")
	}
	targetURL := fmt.Sprintf("%s/%s", n.serverURL, cleanTopic)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, strings.NewReader(body))
	if err != nil {
		return errors.New("构造 ntfy 请求失败")
	}
	req.Header.Set("Title", title)
	if clickURL != "" {
		req.Header.Set("Click", clickURL)
	}

	resp, err := n.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("ntfy 请求失败 (网络连接异常或请求超时)")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy 返回非成功状态码: %d", resp.StatusCode)
	}
	return nil
}

// ErrWebhookTargetBlocked 表示 Webhook 目标地址被 SSRF 防护策略拦截
var ErrWebhookTargetBlocked = errors.New("webhook 目标地址不在允许范围（禁止访问内网或本机地址）")

var (
	cgnatPrefix        = netip.MustParsePrefix("100.64.0.0/10")
	thisNetPrefix      = netip.MustParsePrefix("0.0.0.0/8")
	reservedIPv4Prefix = netip.MustParsePrefix("240.0.0.0/4")
)

type webhookAllowRule struct {
	host    string
	port    string
	ip      netip.Addr
	hasIP   bool
	cidr    netip.Prefix
	hasCIDR bool
}

func normalizeWebhookHost(host string) string {
	trimmed := strings.TrimSpace(host)
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	return strings.TrimSuffix(strings.ToLower(trimmed), ".")
}

func parseWebhookIP(host string) (netip.Addr, bool) {
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Unmap().WithZone(""), true
	}
	return netip.Addr{}, false
}

func parseWebhookAllowRules(allowedHosts []string) []webhookAllowRule {
	rules := make([]webhookAllowRule, 0, len(allowedHosts))
	for _, raw := range allowedHosts {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if prefix, err := netip.ParsePrefix(entry); err == nil {
			masked := prefix.Masked()
			if masked.Addr().Is4In6() {
				unmapped := masked.Addr().Unmap()
				bits := masked.Bits() - 96
				if bits >= 0 && bits <= 32 {
					masked = netip.PrefixFrom(unmapped, bits).Masked()
				}
			}
			rules = append(rules, webhookAllowRule{cidr: masked, hasCIDR: true})
			continue
		}
		bare := strings.TrimSuffix(strings.TrimPrefix(entry, "["), "]")
		if addr, err := netip.ParseAddr(bare); err == nil {
			rules = append(rules, webhookAllowRule{ip: addr.Unmap().WithZone(""), hasIP: true})
			continue
		}
		if h, p, err := net.SplitHostPort(entry); err == nil && strings.TrimSpace(p) != "" {
			normHost := normalizeWebhookHost(h)
			if addr, isIP := parseWebhookIP(normHost); isIP {
				rules = append(rules, webhookAllowRule{ip: addr, hasIP: true, port: strings.TrimSpace(p)})
			} else if normHost != "" {
				rules = append(rules, webhookAllowRule{host: normHost, port: strings.TrimSpace(p)})
			}
			continue
		}
		if normHost := normalizeWebhookHost(entry); normHost != "" {
			rules = append(rules, webhookAllowRule{host: normHost})
		}
	}
	return rules
}

func isRestrictedWebhookIP(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	if !ip.IsValid() {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip.Is4() {
		return cgnatPrefix.Contains(ip) || thisNetPrefix.Contains(ip) || reservedIPv4Prefix.Contains(ip)
	}
	return false
}

func isRestrictedWebhookHostname(host string) bool {
	if host == "" {
		return true
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		host == "local" || strings.HasSuffix(host, ".local") ||
		host == "internal" || strings.HasSuffix(host, ".internal") {
		return true
	}
	if !strings.Contains(host, ".") {
		return true
	}
	parts := strings.Split(host, ".")
	last := parts[len(parts)-1]
	if last != "" {
		if _, err := strconv.ParseUint(last, 0, 64); err == nil {
			return true
		}
	}
	return false
}

func matchesAllowRules(host, port string, ip *netip.Addr, rules []webhookAllowRule) bool {
	var parsedHostIP netip.Addr
	var hasHostIP bool
	if ip != nil {
		parsedHostIP = ip.Unmap().WithZone("")
		hasHostIP = parsedHostIP.IsValid()
	} else if hIP, ok := parseWebhookIP(host); ok {
		parsedHostIP = hIP
		hasHostIP = true
	}

	for _, rule := range rules {
		if rule.port != "" && rule.port != port {
			continue
		}
		if rule.hasCIDR {
			if hasHostIP && rule.cidr.Contains(parsedHostIP) {
				return true
			}
			continue
		}
		if rule.hasIP {
			if hasHostIP && rule.ip == parsedHostIP {
				return true
			}
			continue
		}
		if rule.host != "" && host != "" && rule.host == host {
			return true
		}
	}
	return false
}

func effectiveWebhookPort(u *url.URL) string {
	if p := strings.TrimSpace(u.Port()); p != "" {
		return p
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	return "80"
}

func defaultLookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

// IsWebhookTargetAllowed 校验 Webhook URL 格式合法性及管理员允许目标范围（SSRF 防护）
func IsWebhookTargetAllowed(rawURL string, allowedHosts []string) error {
	return isWebhookTargetAllowedWithLookup(context.Background(), rawURL, allowedHosts, defaultLookupIPAddr)
}

func isWebhookTargetAllowedWithLookup(
	ctx context.Context,
	rawURL string,
	allowedHosts []string,
	lookupFn func(ctx context.Context, host string) ([]net.IPAddr, error),
) error {
	targetURL := strings.TrimSpace(rawURL)
	if targetURL == "" {
		return errors.New("webhook url 不能为空")
	}
	parsed, parseErr := url.Parse(targetURL)
	if parseErr != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Hostname()) == "" || parsed.User != nil {
		return errors.New("webhook url 必须是合法且无内嵌凭据的 HTTP(S) 地址")
	}

	host := normalizeWebhookHost(parsed.Hostname())
	port := effectiveWebhookPort(parsed)
	rules := parseWebhookAllowRules(allowedHosts)

	if ip, isIP := parseWebhookIP(host); isIP {
		if isRestrictedWebhookIP(ip) && !matchesAllowRules(host, port, &ip, rules) {
			return ErrWebhookTargetBlocked
		}
		return nil
	}

	if isRestrictedWebhookHostname(host) {
		if !matchesAllowRules(host, port, nil, rules) {
			return ErrWebhookTargetBlocked
		}
		return nil
	}

	if lookupFn == nil {
		lookupFn = defaultLookupIPAddr
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	addrs, err := lookupFn(lookupCtx, host)
	if err != nil || len(addrs) == 0 {
		// 常见域名在离线或 DNS 暂不可达环境下放行至拨号阶段由 DialContext 强制校验
		return nil
	}

	for _, a := range addrs {
		ip, ok := netip.AddrFromSlice(a.IP)
		if !ok {
			continue
		}
		ip = ip.Unmap().WithZone("")
		if isRestrictedWebhookIP(ip) && !matchesAllowRules(host, port, &ip, rules) {
			return ErrWebhookTargetBlocked
		}
	}
	return nil
}

type WebhookSender struct {
	httpClient   *http.Client
	allowedHosts []string
	lookupIPAddr func(ctx context.Context, host string) ([]net.IPAddr, error)
	dialContext  func(ctx context.Context, network, addr string) (net.Conn, error)
}

func NewWebhookSender(allowedHosts ...[]string) *WebhookSender {
	var flat []string
	for _, group := range allowedHosts {
		for _, h := range group {
			if trimmed := strings.TrimSpace(h); trimmed != "" {
				flat = append(flat, trimmed)
			}
		}
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	w := &WebhookSender{
		allowedHosts: flat,
		lookupIPAddr: defaultLookupIPAddr,
		dialContext:  dialer.DialContext,
	}
	transport := &http.Transport{
		DialContext:           w.safeDialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DisableKeepAlives:     true,
		ForceAttemptHTTP2:     true,
	}
	w.httpClient = &http.Client{
		Timeout:       10 * time.Second,
		Transport:     transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
	}
	return w
}

func (w *WebhookSender) safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	cleanHost := normalizeWebhookHost(host)
	rules := parseWebhookAllowRules(w.allowedHosts)

	dialFn := w.dialContext
	if dialFn == nil {
		dialFn = (&net.Dialer{Timeout: 10 * time.Second}).DialContext
	}

	if ip, isIP := parseWebhookIP(cleanHost); isIP {
		if isRestrictedWebhookIP(ip) && !matchesAllowRules(cleanHost, port, &ip, rules) {
			return nil, ErrWebhookTargetBlocked
		}
		return dialFn(ctx, network, net.JoinHostPort(ip.String(), port))
	}

	if isRestrictedWebhookHostname(cleanHost) && !matchesAllowRules(cleanHost, port, nil, rules) {
		return nil, ErrWebhookTargetBlocked
	}

	lookupFn := w.lookupIPAddr
	if lookupFn == nil {
		lookupFn = defaultLookupIPAddr
	}
	addrs, err := lookupFn(ctx, cleanHost)
	if err != nil || len(addrs) == 0 {
		return nil, errors.New("webhook 域名解析失败")
	}

	validatedTargets := make([]string, 0, len(addrs))
	for _, a := range addrs {
		ip, ok := netip.AddrFromSlice(a.IP)
		if !ok {
			continue
		}
		ip = ip.Unmap().WithZone("")
		if isRestrictedWebhookIP(ip) && !matchesAllowRules(cleanHost, port, &ip, rules) {
			return nil, ErrWebhookTargetBlocked
		}
		ipStr := ip.String()
		if a.Zone != "" {
			ipStr = ipStr + "%" + a.Zone
		}
		validatedTargets = append(validatedTargets, net.JoinHostPort(ipStr, port))
	}
	if len(validatedTargets) == 0 {
		return nil, ErrWebhookTargetBlocked
	}

	var lastErr error
	for _, targetAddr := range validatedTargets {
		conn, dialErr := dialFn(ctx, network, targetAddr)
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	return nil, lastErr
}

type webhookPayload struct {
	Event   string            `json:"event"`
	Title   string            `json:"title"`
	Body    string            `json:"body"`
	URL     string            `json:"url,omitempty"`
	Text    string            `json:"text"`
	MsgType string            `json:"msg_type"`
	Content map[string]string `json:"content"`
}

func (w *WebhookSender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	targetURL := strings.TrimSpace(topic)
	if err := isWebhookTargetAllowedWithLookup(ctx, targetURL, w.allowedHosts, w.lookupIPAddr); err != nil {
		return err
	}

	textMsg := fmt.Sprintf("%s\n%s", title, body)
	if strings.TrimSpace(clickURL) != "" {
		textMsg = fmt.Sprintf("%s\n%s\n%s", title, body, clickURL)
	}

	payload := webhookPayload{
		Event:   "reminder",
		Title:   title,
		Body:    body,
		URL:     clickURL,
		Text:    textMsg,
		MsgType: "text",
		Content: map[string]string{"text": textMsg},
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(data))
	if err != nil {
		return errors.New("构造 webhook 请求失败")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, ErrWebhookTargetBlocked) {
			return ErrWebhookTargetBlocked
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// 脱敏：不泄露含 token/secret 查询参数的 Webhook URL
		return errors.New("webhook 请求失败 (网络连接异常或请求超时)")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook 返回非成功状态码: %d", resp.StatusCode)
	}
	return nil
}

type EmailSender struct {
	host     string
	port     int
	user     string
	pass     string
	from     string
	mockMode bool
	sendMail func(addr string, a smtp.Auth, from string, to []string, msg []byte) error
}

func NewEmailSender(host string, port int, user, pass, from string, mockMode bool) *EmailSender {
	if port <= 0 {
		port = 587
	}
	return &EmailSender{
		host:     strings.TrimSpace(host),
		port:     port,
		user:     strings.TrimSpace(user),
		pass:     pass,
		from:     strings.TrimSpace(from),
		mockMode: mockMode,
	}
}

func (e *EmailSender) sendSMTPWithContext(ctx context.Context, addr string, auth smtp.Auth, fromAddr string, to []string, msg []byte) error {
	deadline, hasDeadline := ctx.Deadline()
	if !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		deadline, _ = ctx.Deadline()
	}

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(deadline)

	done := make(chan struct{})
	var closeOnce sync.Once
	closeConn := func() {
		closeOnce.Do(func() {
			_ = conn.Close()
		})
	}
	defer closeConn()
	defer close(done)

	go func() {
		select {
		case <-ctx.Done():
			closeConn()
		case <-done:
		}
	}()

	var client *smtp.Client
	if e.port == 465 {
		tlsCfg := &tls.Config{
			ServerName: e.host,
			MinVersion: tls.VersionTLS12,
		}
		tlsConn := tls.Client(conn, tlsCfg)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return err
		}
		client, err = smtp.NewClient(tlsConn, e.host)
		if err != nil {
			return err
		}
	} else {
		client, err = smtp.NewClient(conn, e.host)
		if err != nil {
			return err
		}
		if ok, _ := client.Extension("STARTTLS"); ok {
			tlsCfg := &tls.Config{
				ServerName: e.host,
				MinVersion: tls.VersionTLS12,
			}
			if err := client.StartTLS(tlsCfg); err != nil {
				_ = client.Close()
				return err
			}
		}
	}
	defer func() {
		_ = client.Close()
	}()

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return err
			}
		}
	}
	if err := client.Mail(fromAddr); err != nil {
		return err
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return err
		}
	}
	wc, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func (e *EmailSender) Send(ctx context.Context, topic, title, body, clickURL string) error {
	recipient := strings.TrimSpace(topic)
	if recipient == "" {
		return errors.New("通知邮箱不能为空")
	}
	if strings.ContainsAny(recipient, "\r\n") || strings.ContainsAny(title, "\r\n") {
		return errors.New("邮件头部参数不合法")
	}

	if e.mockMode || e.host == "" {
		// 脱敏日志：不打印收件人邮箱、提醒正文或 SMTP 凭据
		log.Printf("[Email Notification Mock] 标题: %s | 点击链接: %s", title, clickURL)
		return nil
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	fromAddr := e.from
	if fromAddr == "" {
		fromAddr = e.user
	}
	if fromAddr == "" {
		fromAddr = "chronolog@localhost"
	}
	if strings.ContainsAny(fromAddr, "\r\n") {
		return errors.New("发件人地址配置不合法")
	}

	encodedSubject := mime.BEncoding.Encode("utf-8", title)
	contentBody := body
	if strings.TrimSpace(clickURL) != "" {
		contentBody = fmt.Sprintf("%s\n\n点击查看详情: %s", body, clickURL)
	}
	rawMsg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		fromAddr, recipient, encodedSubject, contentBody)

	var auth smtp.Auth
	if e.user != "" || e.pass != "" {
		auth = smtp.PlainAuth("", e.user, e.pass, e.host)
	}
	addr := net.JoinHostPort(e.host, strconv.Itoa(e.port))

	var sendErr error
	if e.sendMail != nil {
		sendErr = e.sendMail(addr, auth, fromAddr, []string{recipient}, []byte(rawMsg))
	} else {
		sendErr = e.sendSMTPWithContext(ctx, addr, auth, fromAddr, []string{recipient}, []byte(rawMsg))
	}
	if sendErr != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("email 发送失败 (SMTP 服务异常或配置有误)")
	}
	return nil
}

// Dispatcher 按用户配置渠道分发通知（支持 mock / remote 模式）
type Dispatcher struct {
	mode           string
	defaultChannel string
	senders        map[string]NotificationSender
	mock           NotificationSender
}

func NewDispatcher(mode, defaultChannel string, senders map[string]NotificationSender) *Dispatcher {
	cleanMode := strings.ToLower(strings.TrimSpace(mode))
	if cleanMode == "" {
		cleanMode = "mock"
	}
	cleanCh := strings.ToLower(strings.TrimSpace(defaultChannel))
	if cleanCh == "" {
		cleanCh = storage.DefaultNotifyChannel
	}
	copied := make(map[string]NotificationSender, len(senders))
	for k, v := range senders {
		copied[strings.ToLower(strings.TrimSpace(k))] = v
	}
	return &Dispatcher{
		mode:           cleanMode,
		defaultChannel: cleanCh,
		senders:        copied,
		mock:           &MockSender{},
	}
}

func NewDispatcherFromConfig(cfg *config.Config) *Dispatcher {
	mode := "mock"
	defaultCh := storage.DefaultNotifyChannel
	barkServer := "https://api.day.app"
	ntfyServer := "https://ntfy.sh"
	var smtpHost, smtpUser, smtpPass, smtpFrom string
	var allowedWebhookHosts []string
	smtpPort := 587
	if cfg != nil {
		if cfg.Notifications.Mode != "" {
			mode = cfg.Notifications.Mode
		}
		if cfg.Notifications.Channel != "" {
			defaultCh = cfg.Notifications.Channel
		}
		if cfg.Notifications.BarkServer != "" {
			barkServer = cfg.Notifications.BarkServer
		}
		if cfg.Notifications.NtfyServer != "" {
			ntfyServer = cfg.Notifications.NtfyServer
		}
		allowedWebhookHosts = cfg.Notifications.AllowedWebhookHosts
		smtpHost = cfg.Notifications.SMTPHost
		smtpPort = cfg.Notifications.SMTPPort
		smtpUser = cfg.Notifications.SMTPUser
		smtpPass = cfg.Notifications.SMTPPass
		smtpFrom = cfg.Notifications.SMTPFrom
	}

	isMock := strings.ToLower(mode) != "remote"
	senders := map[string]NotificationSender{
		"bark":    NewBarkSender(barkServer),
		"ntfy":    NewNtfySender(ntfyServer),
		"webhook": NewWebhookSender(allowedWebhookHosts),
		"email":   NewEmailSender(smtpHost, smtpPort, smtpUser, smtpPass, smtpFrom, isMock),
	}
	return NewDispatcher(mode, defaultCh, senders)
}

func ResolveUserChannelAndTarget(user *storage.User, defaultChannel string) (channel, target string) {
	channel = strings.ToLower(strings.TrimSpace(defaultChannel))
	if user != nil && strings.TrimSpace(user.NotifyChannel) != "" {
		channel = strings.ToLower(strings.TrimSpace(user.NotifyChannel))
	}
	if channel == "" {
		channel = storage.DefaultNotifyChannel
	}
	if user == nil {
		return channel, ""
	}
	switch channel {
	case "webhook":
		target = strings.TrimSpace(user.WebhookURL)
	case "email":
		target = strings.TrimSpace(user.NotifyEmail)
		if target == "" {
			target = strings.TrimSpace(user.Email)
		}
	default:
		target = strings.TrimSpace(user.NtfyTopic)
	}
	return channel, target
}

func (d *Dispatcher) SendForUser(ctx context.Context, user *storage.User, title, body, clickURL string) (string, error) {
	channel, target := ResolveUserChannelAndTarget(user, d.defaultChannel)
	return channel, d.SendToChannel(ctx, channel, target, title, body, clickURL)
}

func (d *Dispatcher) SendToChannel(ctx context.Context, channel, target, title, body, clickURL string) error {
	ch := strings.ToLower(strings.TrimSpace(channel))
	if ch == "" {
		ch = d.defaultChannel
	}
	if d.mode == "mock" {
		return d.mock.Send(ctx, target, title, body, clickURL)
	}
	return d.SendDirect(ctx, ch, target, title, body, clickURL)
}

// SendDirect 直接按指定渠道真实发送器派发通知（由调用方把控 mock/remote 模式判定）
func (d *Dispatcher) SendDirect(ctx context.Context, channel, target, title, body, clickURL string) error {
	ch := strings.ToLower(strings.TrimSpace(channel))
	if ch == "" {
		ch = d.defaultChannel
	}
	sender, ok := d.senders[ch]
	if !ok || sender == nil {
		return fmt.Errorf("不支持的通知渠道: %s", ch)
	}
	return sender.Send(ctx, target, title, body, clickURL)
}

type Scheduler struct {
	baseDataDir   string
	appBaseURL    string
	mdStore       *storage.MarkdownStore
	indexMgr      *storage.IndexManager
	accountStore  *storage.AccountStore
	sender        NotificationSender
	dispatcher    *Dispatcher
	loc           *time.Location
	checkInterval time.Duration
	stopChan      chan struct{}
	stopCtx       context.Context
	stopCancel    context.CancelFunc
	wg            sync.WaitGroup
	running       bool
	mu            sync.Mutex
	sentCache     map[string]time.Time
	sentMu        sync.Mutex
}

func NewScheduler(
	baseDataDir string,
	appBaseURL string,
	mdStore *storage.MarkdownStore,
	indexMgr *storage.IndexManager,
	accountStore *storage.AccountStore,
	sender NotificationSender,
	loc *time.Location,
	checkInterval time.Duration,
) *Scheduler {
	if checkInterval <= 0 {
		checkInterval = 60 * time.Second
	}
	stopCtx, stopCancel := context.WithCancel(context.Background())
	return &Scheduler{
		baseDataDir:   baseDataDir,
		appBaseURL:    appBaseURL,
		mdStore:       mdStore,
		indexMgr:      indexMgr,
		accountStore:  accountStore,
		sender:        sender,
		loc:           loc,
		checkInterval: checkInterval,
		stopChan:      make(chan struct{}),
		stopCtx:       stopCtx,
		stopCancel:    stopCancel,
		sentCache:     make(map[string]time.Time),
	}
}

// SetDispatcher 配置多渠道分发器，调度器将按账号设置动态路由推送渠道
func (s *Scheduler) SetDispatcher(d *Dispatcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dispatcher = d
}

// Start 启动后台定时检测协程
func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.stopChan = make(chan struct{})
	s.stopCtx, s.stopCancel = context.WithCancel(context.Background())
	stopCh := s.stopChan
	s.mu.Unlock()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.checkInterval)
		defer ticker.Stop()

		// 启动立即检查一次
		s.checkAndDispatch()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				s.checkAndDispatch()
			}
		}
	}()
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	if s.stopCancel != nil {
		s.stopCancel()
	}
	close(s.stopChan)
	s.mu.Unlock()

	s.wg.Wait()
}

func (s *Scheduler) checkAndDispatch() {
	userDirs, err := s.listUserEmails()
	if err != nil {
		return
	}

	baseURL := s.appBaseURL
	if baseURL == "" {
		baseURL = "https://chronolog.uufang.space"
	}

	s.mu.Lock()
	dispatcher := s.dispatcher
	parentCtx := s.stopCtx
	s.mu.Unlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	for _, email := range userDirs {
		if parentCtx.Err() != nil {
			return
		}
		notes, err := s.mdStore.ListAllNotes(email)
		if err != nil {
			continue
		}

		var user *storage.User
		if s.accountStore != nil {
			user, _ = s.accountStore.GetUserByEmail(email)
		}
		if user != nil && user.IsDisabled {
			continue
		}

		userLoc := s.loc
		if s.accountStore != nil {
			userLoc = s.accountStore.LoadUserLocation(email, s.loc)
		}
		now := time.Now().In(userLoc)

		topic := "default"
		if user != nil && user.NtfyTopic != "" {
			topic = user.NtfyTopic
		}

		for _, note := range notes {
			for _, rem := range note.Reminders {
				// 用户待办为 pending，且推送状态为 pending 或 (failed 且重试次数 < 3) (PT-04)
				canDispatch := rem.Status == "pending" && (rem.NotificationStatus == "pending" || (rem.NotificationStatus == "failed" && rem.NotificationRetries < 3))
				if canDispatch {
					remTime, err := time.Parse(time.RFC3339, rem.RemindAt)
					if err == nil && !remTime.After(now) {
						remID := rem.ID
						noteID := note.ID

						// 检查近期发送缓存防重复推送 (PT-04: 发送后落盘异常重复边界)
						s.sentMu.Lock()
						lastSent, recentlySent := s.sentCache[remID]
						if recentlySent && time.Since(lastSent) < 10*time.Minute {
							s.sentMu.Unlock()
							s.updateReminderStatus(email, noteID, remID, true, userLoc)
							continue
						}
						s.sentMu.Unlock()

						ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
						clickURL := fmt.Sprintf("%s/?note_id=%s", strings.TrimSuffix(baseURL, "/"), noteID)

						var sendErr error
						if dispatcher != nil {
							_, sendErr = dispatcher.SendForUser(ctx, user, "ChronoLog 备忘提醒", rem.Title, clickURL)
						} else if s.sender != nil {
							sendErr = s.sender.Send(ctx, topic, "ChronoLog 备忘提醒", rem.Title, clickURL)
						}
						cancel()

						if parentCtx.Err() != nil {
							return
						}

						if sendErr != nil {
							log.Printf("[提醒推送失败] 笔记ID: %s, 提醒ID: %s: %v", noteID, remID, sendErr)
							s.updateReminderStatus(email, noteID, remID, false, userLoc)
						} else {
							log.Printf("[提醒推送成功] 笔记ID: %s, 提醒ID: %s", noteID, remID)
							s.sentMu.Lock()
							s.sentCache[remID] = time.Now()
							s.sentMu.Unlock()
							s.updateReminderStatus(email, noteID, remID, true, userLoc)
						}
					}
				}
			}
		}
	}
}

func (s *Scheduler) updateReminderStatus(email, noteID, remID string, success bool, loc *time.Location) {
	if loc == nil {
		loc = s.loc
	}
	updatedNote, mutateErr := s.mdStore.MutateNoteAtomic(email, noteID, func(targetNote *storage.Note) error {
		for i := range targetNote.Reminders {
			if targetNote.Reminders[i].ID == remID {
				if success {
					targetNote.Reminders[i].NotificationStatus = "sent"
				} else {
					targetNote.Reminders[i].NotificationStatus = "failed"
					targetNote.Reminders[i].NotificationRetries++
				}
				break
			}
		}
		return nil
	}, loc)

	if mutateErr == nil && updatedNote != nil {
		if idx, err := s.indexMgr.GetUserIndex(email); err == nil {
			_ = idx.IndexNote(updatedNote, loc)
		}
	}
}

func (s *Scheduler) listUserEmails() ([]string, error) {
	usersDir := filepath.Join(s.baseDataDir, "users")
	return storage.ListUserDirs(usersDir)
}
