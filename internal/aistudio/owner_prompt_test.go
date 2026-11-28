package aistudio

import (
	"slices"
	"testing"
)

// TestOwnerPromptMerge 核对三种合并方式与合并后清空提示词
func TestOwnerPromptMerge(t *testing.T) {
	for _, test := range []struct {
		mode string
		want []string
	}{
		{"", []string{"owner", "client"}},
		{"prepend", []string{"owner", "client"}},
		{"append", []string{"client", "owner"}},
		{"replace", []string{"owner"}},
	} {
		request := GenerateRequest{System: []string{"client"}, OwnerSystemPrompt: OwnerSystemPrompt{Text: " owner ", Mode: test.mode}}
		merged := applyOwnerPrompt(request)
		if !slices.Equal(merged.System, test.want) {
			t.Fatalf("mode %q: system = %q, want %q", test.mode, merged.System, test.want)
		}
		if merged.OwnerSystemPrompt.Enabled() {
			t.Fatalf("mode %q: owner prompt 合并后未清空", test.mode)
		}
		if !slices.Equal(request.System, []string{"client"}) {
			t.Fatalf("mode %q: 改动了调用方的 system %q", test.mode, request.System)
		}
	}
	empty := applyOwnerPrompt(GenerateRequest{OwnerSystemPrompt: OwnerSystemPrompt{Text: "owner"}})
	if !slices.Equal(empty.System, []string{"owner"}) {
		t.Fatalf("无客户端系统指令时 system = %q", empty.System)
	}
}

// TestOwnerPromptMatches 核对模型过滤：空列表适用全部模型，支持 models/ 前缀与 * 通配
func TestOwnerPromptMatches(t *testing.T) {
	all := OwnerSystemPrompt{Text: "x"}
	if !all.Matches("gemini-3-pro") || !all.Matches("models/anything") {
		t.Fatal("空模型列表应适用全部模型")
	}
	if (OwnerSystemPrompt{}).Matches("gemini-3-pro") {
		t.Fatal("没有正文的提示词不应适用")
	}
	scoped := OwnerSystemPrompt{Text: "x", Models: []string{"gemini-3*", "models/gemma-4"}}
	for model, want := range map[string]bool{
		"gemini-3-pro": true, "models/gemini-3.8-flash-build": true, "GEMMA-4": true, "gemini-2.5-pro": false, "gemma-4-it": false,
	} {
		if got := scoped.Matches(model); got != want {
			t.Fatalf("Matches(%q) = %v, want %v", model, got, want)
		}
	}
}

// TestOwnerPromptEligible 核对语音与转录生成不带所有者提示词，文本与图片生成带上
func TestOwnerPromptEligible(t *testing.T) {
	prompt := OwnerSystemPrompt{Text: "x"}
	text := modelEntry{model: Model{ID: "gemini-3-pro", Capabilities: map[string]bool{}}}
	if !ownerPromptEligible(GenerateRequest{Model: "gemini-3-pro", OwnerSystemPrompt: prompt}, text) {
		t.Fatal("文本模型应带所有者提示词")
	}
	image := modelEntry{model: Model{ID: "gemini-3-pro-image", Capabilities: map[string]bool{"image_route": true}}}
	if !ownerPromptEligible(GenerateRequest{Model: "gemini-3-pro-image", OwnerSystemPrompt: prompt}, image) {
		t.Fatal("图片模型应带所有者提示词")
	}
	speech := modelEntry{model: Model{ID: "gemini-tts", Capabilities: map[string]bool{"speech_route": true}}}
	if ownerPromptEligible(GenerateRequest{Model: "gemini-tts", OwnerSystemPrompt: prompt}, speech) {
		t.Fatal("语音模型不应带所有者提示词")
	}
	audio := GenerateRequest{Model: "gemini-3-pro", OwnerSystemPrompt: prompt}
	audio.Config.ResponseModalities = []ResponseModality{ResponseModalityAudio}
	if ownerPromptEligible(audio, text) {
		t.Fatal("音频输出不应带所有者提示词")
	}
}

// TestOwnerBidiPrompt 核对 Live 对话会话合并提示词且只合并一次，转录会话不合并
func TestOwnerBidiPrompt(t *testing.T) {
	request := BidiRequest{Model: "gemini-live", Mode: BidiModeLive, SystemInstruction: "client", OwnerSystemPrompt: OwnerSystemPrompt{Text: "owner"}, variant: bidiVariantConversation}
	applyOwnerBidiPrompt(&request)
	applyOwnerBidiPrompt(&request)
	if request.SystemInstruction != "owner\n\nclient" {
		t.Fatalf("system instruction = %q", request.SystemInstruction)
	}
	transcription := BidiRequest{Model: "gemini-transcribe", Mode: BidiModeLive, OwnerSystemPrompt: OwnerSystemPrompt{Text: "owner"}, variant: bidiVariantTranscription}
	applyOwnerBidiPrompt(&transcription)
	if transcription.SystemInstruction != "" {
		t.Fatalf("转录会话 system instruction = %q", transcription.SystemInstruction)
	}
}
