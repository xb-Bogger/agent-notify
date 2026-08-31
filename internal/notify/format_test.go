package notify

import (
	"strings"
	"testing"
	"time"
)

func TestFormatBeijingTimeLong(t *testing.T) {
	// 同一 instant 在三个不同时区下表示，结果都应换算成 UTC+8 + 后缀。
	cases := []struct {
		name string
		loc  *time.Location
		// 输入时刻的统一锚点：2026-08-31 12:00:00 UTC。
		utc time.Time
	}{
		{name: "local UTC+0", loc: time.UTC, utc: time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)},
		{name: "local UTC-5 (PST-like)", loc: time.FixedZone("PST", -5*3600), utc: time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)},
		{name: "local UTC+9 (JST-like)", loc: time.FixedZone("JST", 9*3600), utc: time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatBeijingTimeLong(tc.utc.In(tc.loc))
			want := "2026-08-31 20:00:00"
			if got != want {
				t.Fatalf("FormatBeijingTimeLong() = %q, want %q", got, want)
			}
			if strings.Contains(got, "UTC") {
				t.Fatalf("FormatBeijingTimeLong() = %q, must not embed UTC label (zh-CN convention)", got)
			}
		})
	}
}

func TestFormatBeijingTimeShort(t *testing.T) {
	utc := time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)
	got := FormatBeijingTimeShort(utc.In(time.FixedZone("PST", -8*3600)))
	want := "20:00:00"
	if got != want {
		t.Fatalf("FormatBeijingTimeShort() = %q, want %q", got, want)
	}
	if strings.Contains(got, "UTC") {
		t.Fatalf("FormatBeijingTimeShort() = %q, must not embed UTC label (zh-CN convention)", got)
	}
}

func TestFormatTitle(t *testing.T) {
	tests := []struct {
		name  string
		agent string
		event string
		want  string
	}{
		{name: "claude permission", agent: "claude_code", event: "permission_required", want: "Claude Code 等待授权"},
		{name: "claude failed", agent: "claude_code", event: "run_failed", want: "Claude Code 运行失败"},
		{name: "codex completed", agent: "codex", event: "run_completed", want: "Codex 运行完成"},
		{name: "grok completed", agent: "grok", event: "run_completed", want: "Grok 运行完成"},
		{name: "grok session", agent: "grok", event: "session_start", want: "Grok 会话开始"},
	}

	for _, tt := range tests {
		if got := FormatTitle(tt.agent, tt.event); got != tt.want {
			t.Fatalf("%s: FormatTitle() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestDefaultBody(t *testing.T) {
	if got := DefaultBody("run_completed"); got != "任务已完成，请查看结果" {
		t.Fatalf("DefaultBody() = %q, want %q", got, "任务已完成，请查看结果")
	}
}
