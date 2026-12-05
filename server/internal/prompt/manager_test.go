package prompt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPayloadUsesModelSettingsAndExampleJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "p.yaml")
	os.WriteFile(p, []byte(`system_prompt: test
dynamic_context_template: '{{CURRENT_DATETIME}} {{RAW_CONTENT}}'
model_settings:
  temperature: 0
  max_tokens: 42
few_shot_examples:
  - reference_time: '2026-11-01T10:00:00+08:00'
    input: example
    output:
      polished_content: answer
      tags: []
      reminders: []
`), 0600)
	pm, err := NewPromptManager(p)
	if err != nil {
		t.Fatal(err)
	}
	v, err := pm.BuildPayload("raw", time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.Temperature != 0 || v.MaxTokens != 42 || len(v.FewShotMessages) != 2 || !strings.Contains(v.FewShotMessages[1].Content, `"polished_content"`) || !strings.Contains(v.FewShotMessages[0].Content, "2026-11-01") {
		t.Fatal("wrong payload")
	}
}

func TestDefaultPromptsExampleLoadsCleanly(t *testing.T) {
	examplePath := filepath.Join("..", "..", "..", "config", "prompts.example.yaml")
	pm, err := NewPromptManager(examplePath)
	if err != nil {
		t.Fatalf("加载 prompts.example.yaml 失败: %v", err)
	}
	payload, err := pm.BuildPayload("嗯明天下午三点开会", time.Date(2026, 12, 4, 10, 0, 0, 0, time.FixedZone("CST", 8*3600)), []string{"工作/会议"})
	if err != nil {
		t.Fatalf("渲染 prompts.example.yaml 失败: %v", err)
	}
	if strings.Contains(payload.SystemPrompt, "今日工作进展") || len(payload.FewShotMessages) != 6 {
		t.Fatalf("prompts.example.yaml 内容不符合预期: fewShots=%d", len(payload.FewShotMessages))
	}
	for _, msg := range payload.FewShotMessages {
		for _, banned := range []string{"今日工作进展", "全面修改并确定", "商务沟通"} {
			if strings.Contains(msg.Content, banned) {
				t.Fatalf("prompts.example.yaml few-shot 仍包含官腔套话 %q", banned)
			}
		}
	}
}
