package config

import (
	"strings"
	"testing"
	"time"
)

// TestLoadLegacyEnvAdapts 核对旧版本与手写的 .env 照常加载：BOM、export 前缀、小写键、缺少等号的行、
// 旧写法的布尔与时长、跨行引号值、未闭合引号与已删除的键都不会让加载失败
func TestLoadLegacyEnvAdapts(t *testing.T) {
	content := "\ufeff# old config\n" +
		"export LISTEN_ADDR=127.0.0.1:3000\n" +
		"routing_strategy=fill_first\n" +
		"this line has no equals sign\n" +
		"TEMPORARY_CHAT=false\n" +
		"FAKE_STREAM=yes\n" +
		"REQUEST_TIMEOUT=300\n" +
		"FIRST_EVENT_HEDGE=false\n" +
		"SYSTEM_PROMPT=\"Line one\n" +
		"Line \\\"two\\\"\"\n" +
		"SYSTEM_PROMPT_MODE=after\n" +
		"PROXY_API_KEY='unterminated\n" +
		"AUTO_START=on\n"
	path := writeTestEnv(t, content)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:3000" || cfg.RoutingStrategy != "fill-first" || !cfg.FakeStream || !cfg.AutoStart {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.RequestTimeout != 300*time.Second || cfg.FirstEventHedge != FirstEventHedgeOff {
		t.Fatalf("timeout = %v, hedge = %q", cfg.RequestTimeout, cfg.FirstEventHedge)
	}
	if cfg.SystemPrompt != "Line one\nLine \"two\"" || cfg.SystemPromptMode != SystemPromptAppend {
		t.Fatalf("system prompt = %q, mode = %q", cfg.SystemPrompt, cfg.SystemPromptMode)
	}
	if cfg.ProxyAPIKey != "" {
		t.Fatalf("未闭合引号的值应改用默认值, got %q", cfg.ProxyAPIKey)
	}
	var reasons []string
	for _, item := range cfg.Invalid {
		reasons = append(reasons, item.Key)
	}
	joined := strings.Join(reasons, ",")
	if !strings.Contains(joined, "line 4") || !strings.Contains(joined, "PROXY_API_KEY") {
		t.Fatalf("invalid = %v", reasons)
	}
}

// TestSystemPromptRoundTrip 核对多行系统提示词保存后原样读回，合并方式无效时改用 prepend
func TestSystemPromptRoundTrip(t *testing.T) {
	path := writeTestEnv(t, "")
	cfg := Default()
	cfg.SystemPrompt = "Ты — ассистент.\nОтвечай по-русски. # не комментарий"
	cfg.SystemPromptModels = "gemini-3*,gemma-4"
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.SystemPrompt != cfg.SystemPrompt || loaded.SystemPromptModels != cfg.SystemPromptModels || loaded.SystemPromptMode != SystemPromptPrepend {
		t.Fatalf("loaded = %q %q %q", loaded.SystemPrompt, loaded.SystemPromptModels, loaded.SystemPromptMode)
	}
	invalid, err := Load(writeTestEnv(t, "SYSTEM_PROMPT_MODE=sideways\n"))
	if err != nil || invalid.SystemPromptMode != SystemPromptPrepend || len(invalid.Invalid) != 1 {
		t.Fatalf("invalid = %+v, err = %v", invalid, err)
	}
}
