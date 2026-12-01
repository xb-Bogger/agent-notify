package notify

import (
	"time"
)

// beijingLoc：1991 年起中国大陆全年 UTC+8、无夏令时，用 FixedZone 避免依赖 tzdata
// （Windows 等无 tzdata 的平台不会失败），也与 internal/cli/freeze_test.go 已有用法一致。
var beijingLoc = time.FixedZone("CST", 8*3600)

// FormatBeijingTimeLong 形如 "2026-08-31 20:15:42"，用于 markdown / 卡片
// 时间字段等长上下文；不依赖调用方的本地时区，输入即转 UTC+8。
// 中文用户按约定视为北京时间，不附加 (UTC+8) 后缀——靠项目默认 zh-CN 文案约定。
func FormatBeijingTimeLong(t time.Time) string {
	return t.In(beijingLoc).Format("2006-01-02 15:04:05")
}

// FormatBeijingTimeShort 形如 "20:15:42"，用于 macOS subtitle 等单行短上下文。
func FormatBeijingTimeShort(t time.Time) string {
	return t.In(beijingLoc).Format("15:04:05")
}

func FormatTitle(agent, event string) string {
	return appDisplayName(agent) + " " + eventDisplayName(event)
}

func DefaultBody(event string) string {
	switch event {
	case "session_start":
		return "新的 Agent 会话已开始"
	case "run_completed":
		return "任务已完成，请查看结果"
	default:
		return ""
	}
}

func appDisplayName(agent string) string {
	switch agent {
	case "claude_code":
		return "Claude Code"
	case "codex":
		return "Codex"
	case "zcode":
		return "ZCode"
	case "grok":
		return "Grok"
	case "droid":
		return "Droid"
	case "opencode":
		return "OpenCode"
	case "omp":
		return "OMP (oh-my-pi)"
	case "dsh":
		return "DeepSeek Harness"
	case "antigravity":
		return "Antigravity"
	default:
		return agent
	}
}

func eventDisplayName(event string) string {
	switch event {
	case "session_start":
		return "会话开始"
	case "permission_required":
		return "等待授权"
	case "input_required":
		return "等待输入"
	case "run_completed":
		return "运行完成"
	case "run_failed":
		return "运行失败"
	default:
		return event
	}
}
