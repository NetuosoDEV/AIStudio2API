package aistudio

import (
	"path"
	"strings"
)

// 所有者系统提示词与客户端系统指令的合并方式
const (
	ownerPromptPrepend = "prepend"
	ownerPromptAppend  = "append"
	ownerPromptReplace = "replace"
)

// OwnerSystemPrompt 是服务所有者在设置中为模型配置的系统提示词，经任一 API 的请求都会带上
type OwnerSystemPrompt struct {
	// Text 是系统提示词正文，为空时不改动请求
	Text string
	// Mode 是与客户端系统指令的合并方式：prepend（默认）、append 或 replace
	Mode string
	// Models 是适用的模型 ID 或 * 通配模式，为空时适用全部模型
	Models []string
}

// Enabled 判断提示词是否有正文
func (prompt OwnerSystemPrompt) Enabled() bool {
	return strings.TrimSpace(prompt.Text) != ""
}

// Matches 判断提示词是否适用于模型 model；模型名可带 models/ 前缀，模式不区分大小写
func (prompt OwnerSystemPrompt) Matches(model string) bool {
	if !prompt.Enabled() {
		return false
	}
	if len(prompt.Models) == 0 {
		return true
	}
	model = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(model), "models/"))
	for _, pattern := range prompt.Models {
		pattern = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(pattern), "models/"))
		if pattern == "" {
			continue
		}
		if pattern == "*" || pattern == model {
			return true
		}
		if matched, err := path.Match(pattern, model); err == nil && matched {
			return true
		}
	}
	return false
}

// mergeSystem 按合并方式把所有者提示词与客户端的各段系统指令合并
func (prompt OwnerSystemPrompt) mergeSystem(system []string) []string {
	text := strings.TrimSpace(prompt.Text)
	switch strings.ToLower(strings.TrimSpace(prompt.Mode)) {
	case ownerPromptReplace:
		return []string{text}
	case ownerPromptAppend:
		merged := make([]string, 0, len(system)+1)
		return append(append(merged, system...), text)
	default:
		merged := make([]string, 0, len(system)+1)
		return append(append(merged, text), system...)
	}
}

// mergeText 按合并方式把所有者提示词与一段客户端系统指令合并
func (prompt OwnerSystemPrompt) mergeText(system string) string {
	var parts []string
	for _, part := range prompt.mergeSystem([]string{system}) {
		if strings.TrimSpace(part) != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "\n\n")
}

// ownerPromptEligible 判断本次生成能否带系统指令：语音、音乐、转录与视频生成不接受系统指令，其余模型（含图片生成）都适用
func ownerPromptEligible(request GenerateRequest, entry modelEntry) bool {
	if !request.OwnerSystemPrompt.Matches(request.Model) && !request.OwnerSystemPrompt.Matches(entry.model.ID) {
		return false
	}
	capabilities := entry.model.Capabilities
	if capabilities["speech_route"] || capabilities["music_route"] || capabilities["transcription_output"] || capabilities["video_route"] {
		return false
	}
	if request.Config.SpeechConfig != nil || request.Config.TranscriptionConfig != nil || request.Config.VideoConfig != nil {
		return false
	}
	for _, modality := range request.Config.ResponseModalities {
		if modality == ResponseModalityAudio {
			return false
		}
	}
	return true
}

// applyOwnerPrompt 把所有者系统提示词合并进请求的系统指令，合并后清空提示词，同一请求续写或重试时不再重复合并
func applyOwnerPrompt(request GenerateRequest) GenerateRequest {
	request.System = request.OwnerSystemPrompt.mergeSystem(request.System)
	request.OwnerSystemPrompt = OwnerSystemPrompt{}
	return request
}

// applyOwnerBidiPrompt 把所有者系统提示词合并进 Live 对话会话的系统指令，翻译、转录与音乐会话不接受系统指令
func applyOwnerBidiPrompt(request *BidiRequest) {
	if request.Mode != BidiModeLive || request.variant != bidiVariantConversation || !request.OwnerSystemPrompt.Matches(request.Model) {
		return
	}
	request.SystemInstruction = request.OwnerSystemPrompt.mergeText(request.SystemInstruction)
	request.OwnerSystemPrompt = OwnerSystemPrompt{}
}
