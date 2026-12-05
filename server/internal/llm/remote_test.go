package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRemotePayloadAndSafeErrors(t *testing.T) {
	for _, scenario := range []string{"valid", "http", "envelope", "oversized"} {
		t.Run(scenario, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer dummy" {
					t.Error("request contract")
				}
				var body chatCompletionRequest
				json.NewDecoder(r.Body).Decode(&body)
				if body.Temperature != nil || body.MaxTokens != 42 || len(body.Messages) != 4 {
					t.Error("model parameters or examples not sent")
				}
				switch scenario {
				case "http":
					w.WriteHeader(502)
					w.Write([]byte("PRIVATE_CANARY"))
				case "envelope":
					w.Write([]byte(`{"error":{"message":"PRIVATE_CANARY"}}`))
				case "oversized":
					w.Write([]byte(strings.Repeat("x", (1<<20)+1)))
				default:
					json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"polished_content":"ok","tags":[],"reminders":[]}`}}}})
				}
			}))
			defer srv.Close()
			c := NewRemoteClient(srv.URL+"/v1", "dummy", "fixture", time.Second)
			_, err := c.ProcessNote(context.Background(), &PromptPayload{SystemPrompt: "s", UserPrompt: "u", Temperature: 0, MaxTokens: 42, FewShotMessages: []ChatMessage{{Role: "user", Content: "eg"}, {Role: "assistant", Content: "answer"}}})
			if scenario == "valid" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || strings.Contains(err.Error(), "PRIVATE_CANARY") {
				t.Fatal("unsafe error or accepted invalid response")
			}
		})
	}
}

func TestRejectInvalidFields(t *testing.T) {
	for _, s := range []string{`null`, `{}`, `{"polished_content":""}`, `{"polished_content":"ok","tags":[],"reminders":[{"title":"x","remind_at":"2026-11-07T10:00:00"}]}`, `{"polished_content":"ok","tags":[],"reminders":[{"title":"x","remind_at":"not-date"}]}`} {
		if _, err := ParseAIResponse(s); err == nil {
			t.Fatalf("accepted %s", s)
		}
	}
}

func TestDeepSeekThinkTagAndMultiLevelTags(t *testing.T) {
	sample := `<think>
用户想记录明天的会议，并加上多层级标签。
</think>
` + "```json\n" + `{
  "polished_content": "### 方案讨论会\n- 明天下午开会讨论新架构。",
  "tags": ["工作/项目/架构", "个人/待办"],
  "reminders": [
    {
      "title": "方案讨论会",
      "remind_at": "2026-11-08T15:00:00+08:00",
      "reason": "用户提及明天下午开会"
    }
  ]
}` + "\n```"

	res, err := ParseAIResponse(sample)
	if err != nil {
		t.Fatalf("ParseAIResponse failed for DeepSeek sample: %v", err)
	}
	if len(res.Tags) != 2 || res.Tags[0] != "工作/项目/架构" {
		t.Fatalf("unexpected tags: %+v", res.Tags)
	}
	if len(res.Reminders) != 1 || res.Reminders[0].Status != "pending" || res.Reminders[0].NotificationStatus != "pending" {
		t.Fatalf("unexpected reminders: %+v", res.Reminders)
	}
}

func TestRemoteGenerateMarkdown_CleaningReasoningRetryAndSafety(t *testing.T) {
	t.Run("strips think and outer markdown fence while keeping inner code blocks", func(t *testing.T) {
		attempts := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts++
			var body chatCompletionRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			if body.Temperature == nil || *body.Temperature != 0.4 || body.MaxTokens != 2500 {
				t.Errorf("unexpected params: temp=%v max=%d", body.Temperature, body.MaxTokens)
			}
			if attempts == 1 {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte("PRIVATE_CANARY_502"))
				return
			}
			reply := "<think>\n分析一周工作记录\n</think>\n```markdown\n# 工作周报\n\n- 完成复盘模块\n\n```go\nfmt.Println(\"ok\")\n```\n```"
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
			})
		}))
		defer srv.Close()

		c := NewRemoteClient(srv.URL+"/v1", "secret-key", "gpt-4o-mini", 5*time.Second)
		md, err := c.GenerateMarkdown(context.Background(), "sys", "usr", 0.4, 2500)
		if err != nil {
			t.Fatalf("GenerateMarkdown 失败: %v", err)
		}
		if attempts != 2 {
			t.Fatalf("预期 502 后自动重试 1 次（共 2 次），实际 %d 次", attempts)
		}
		if strings.Contains(md, "<think>") || strings.HasPrefix(md, "```markdown") {
			t.Fatalf("未清理 think 标签或外层 markdown 围栏: %q", md)
		}
		if !strings.Contains(md, "# 工作周报") || !strings.Contains(md, "```go") {
			t.Fatalf("正文或内嵌代码块被误删: %q", md)
		}
	})

	t.Run("omits temperature for reasoning models", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body chatCompletionRequest
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Temperature != nil {
				t.Errorf("推理模型不应发送 temperature，得到: %v", *body.Temperature)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{"message": map[string]any{"content": "## 复盘结论\n- 一切正常"}}},
			})
		}))
		defer srv.Close()

		c := NewRemoteClient(srv.URL+"/v1", "k", "deepseek-reasoner", 3*time.Second)
		md, err := c.GenerateMarkdown(context.Background(), "sys", "usr", 0.5, 2000)
		if err != nil || !strings.Contains(md, "复盘结论") {
			t.Fatalf("推理模型生成失败: md=%q err=%v", md, err)
		}
	})

	t.Run("sanitizes upstream error and rejects oversized body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("PRIVATE_CANARY_API_KEY"))
		}))
		defer srv.Close()

		c := NewRemoteClient(srv.URL+"/v1", "k", "gpt-4o", 2*time.Second)
		_, err := c.GenerateMarkdown(context.Background(), "sys", "usr", 0.4, 500)
		if err == nil || strings.Contains(err.Error(), "PRIVATE_CANARY") {
			t.Fatalf("错误信息未脱敏或未报错: %v", err)
		}
	})
}

func TestCleanMarkdownResponse_PreservesMultipleCodeBlocks(t *testing.T) {
	input := "```go\nfmt.Println(1)\n```\n\n中间说明文字\n\n```bash\necho hi\n```"
	out, err := CleanMarkdownResponse(input)
	if err != nil {
		t.Fatalf("CleanMarkdownResponse 失败: %v", err)
	}
	if out != input {
		t.Fatalf("多段独立代码块不应被错误剥离:\ngot:  %q\nwant: %q", out, input)
	}

	wrappedPlain := "```\n# 每日总结\n- 完成了测试\n```"
	outPlain, err := CleanMarkdownResponse(wrappedPlain)
	if err != nil {
		t.Fatalf("CleanMarkdownResponse plain fence 失败: %v", err)
	}
	if outPlain != "# 每日总结\n- 完成了测试" {
		t.Fatalf("裸围栏剥离结果不符: %q", outPlain)
	}

	if _, err := CleanMarkdownResponse("<think>only thought</think>   "); err == nil {
		t.Fatalf("仅含思考过程无正文时应报错")
	}
}

func TestMockAndDynamicClient_GenerateMarkdown(t *testing.T) {
	mock := NewMockClient()
	dyn := NewDynamicClient(mock)

	prompt := strings.Join([]string{
		"复盘模板：工作周报 (weekly_report)",
		"时间范围：2026-11-28 ~ 2026-12-04",
		"标签筛选：工作/后端",
		"统计概览：共 2 条笔记，已完成待办 1 项，待处理待办 1 项",
		"补充要求：突出关键交付",
		"",
		"## 待办清单",
		"- [x] 完成数据库迁移 (2026-12-01 10:00)",
		"- [ ] 补齐端到端测试 (2026-12-05 15:00)",
		"",
		"## 笔记记录（按时间正序）",
		"",
		"### 2026-12-01 09:30",
		"标签：#工作/后端",
		"完成了复盘存储层设计与单元测试。",
	}, "\n")

	out, err := dyn.GenerateMarkdown(context.Background(), "sys", prompt, 0.4, 1500)
	if err != nil {
		t.Fatalf("MockClient.GenerateMarkdown 失败: %v", err)
	}
	for _, want := range []string{"工作周报", "2026-11-28 ~ 2026-12-04", "工作/后端", "完成数据库迁移", "补齐端到端测试", "完成了复盘存储层设计", "突出关键交付"} {
		if !strings.Contains(out, want) {
			t.Errorf("Mock 复盘输出缺少关键要素 %q:\n%s", want, out)
		}
	}

	if _, err := mock.GenerateMarkdown(context.Background(), "sys", "[fail] 模拟异常", 0.4, 500); err == nil {
		t.Fatalf("[fail] 应触发 Mock 模拟错误")
	}
}
