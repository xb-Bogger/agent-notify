# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Agent Notify hooks into lifecycle events of AI coding agents (Claude Code, Codex, ZCode, Grok, Droid, OpenCode, OMP/oh-my-pi, DeepSeek Harness, Antigravity) and pushes notifications to desktop and phone (system notifications, Feishu, WeChat Work, DingTalk, Bark, ntfy, Slack). Distributed as a Go binary via an npx launcher (`npx agent-notify`) that downloads the platform binary from GitHub Releases into `~/.agent-notify/`.

## Commands

```bash
make build            # Build to bin/agent-notify (ldflags inject internal/cli.Version)
make build-all        # 6-target matrix (darwin/linux × amd64/arm64 + windows)
make test             # go test -v ./...
make test-coverage    # coverage.out + coverage.html
go test ./internal/notify -run TestName   # Run a single test (also: -run TestName -count=1 to bypass cache)
make lint             # golangci-lint run ./...
make fmt              # gofmt -s -w .
make vet              # go vet ./...
make doctor           # Build then run `./bin/agent-notify doctor`
make local            # Build and overwrite ~/.agent-notify/agent-notify(.exe) — bypasses the npx download dance for local dev
cd npx && npm test    # Node launcher tests (node --test)

make release VERSION=v0.x.y   # Tag + push; release.yml builds the matrix, uploads GH Release, then npm publishes (npm is NOT run manually — see comments in Makefile)
```

`make local` is the inner dev loop: it puts a freshly built binary directly at the path the npx launcher already execs, so you don't need to wait for a release or run the full install flow. After `make local`, `npx agent-notify` will pick up your changes immediately.

The release workflow (`.github/workflows/release.yml`) builds the 6-target matrix on tag push and bundles the prebuilt helpers from `thirdparty/helper/` into the platform archives (macOS: `terminal-notifier.app` + `mac-focus-helper`; Windows: `toast-focus-helper.exe`).

## Architecture

The binary has two personalities:
1. **Interactive TUI** (`agent-notify` / `init`, `doctor`, `test`, `status`, `freeze`, `unfreeze`, `send`, plus per-agent `claude`/`codex`/`zcode`/`grok`/`droid`/`opencode`/`omp`/`dsh`/`antigravity` subcommands) — setup wizard that writes `~/.agent-notify/config.yaml` and installs hooks into each agent's config file.
2. **Hook handlers** (`handle-claude-hook`, `handle-codex-hook`, `handle-zcode-hook`, `handle-grok-hook`, `handle-droid-hook`, `handle-opencode-hook`, `handle-omp-hook`, `handle-dsh-hook`, `handle-antigravity-hook`) — invoked by the agents themselves; read a hook event JSON from stdin, normalize it, and fan out notifications. These run headless and must never block or prompt.
3. **Direct sender** (`send`) — sends a custom message through one configured channel, bypassing agent event filtering and deduplication for explicit CLI calls.

Event flow: agent fires hook → `internal/cli/handler_*.go` → `internal/<agent>hooks/event.go` parses stdin JSON and maps agent-specific events to normalized events (`permission_required`, `input_required`, `run_completed`, `run_failed`, `session_start`) → `internal/agenthooks.Dispatch` → `internal/notify.Dispatcher.SendAll` fans out to enabled channel `Sender`s with dedupe.

Within `internal/agenthooks.Dispatch`: every event detects the source app via inherited env (`notify.DetectSourceApp`), resolves workspace (Windows stdin's `?` mangling of CJK paths is corrected via env/Getwd), and the `session_start` event is a pure side-effect — it only captures the active window for click-to-focus (Linux EWMH, macOS helper, winfocus on Windows) and never produces a notification. Other events apply any cached focus capture, drop senders currently listed in `freeze.json`, then dispatch with per-(agent,session,event,content-hash,sender) dedupe from `internal/state`.

Key packages:

- `internal/cli` — cobra commands, setup wizard menus/prompts (uses survey/v2).
- `internal/claudehooks`, `codexhooks`, `zcodehooks`, `grokhooks`, `droidhooks`, `opencodehooks`, `omphooks`, `dshhooks`, `antigravityhooks` — one package per agent, each with the same shape: `event.go` (stdin JSON → normalized `notify.Message`), `settings.go` (read/write hook registration in that agent's config file: `~/.claude/settings.json`, `~/.codex/hooks.json`, `~/.zcode/cli/config.json`, `~/.grok/hooks/agent-notify.json`, `~/.factory/hooks.json`, `~/.gemini/config/hooks.json`), `handler.go` (glue). Adding an agent means: add a `<agent>hooks` package with this shape, implement `agentintegrations.Integration` for it (Name / DetectInstalled / SettingsPath(scope) / Install / Uninstall / IsHookInstalled — where `scope` is `"user"` or `"project"`), wire it into `internal/agenthooks/dispatch.go:buildSenders`, and add a per-agent cobra command in `internal/cli/`.
- `internal/agentintegrations` — the `Integration` interface that every agent must implement (detection, settings path resolution, install/uninstall that preserves the user's other hooks, `IsHookInstalled`). One file per agent.
- `internal/agenthooks` — `Dispatch`: detects source app from inherited env, resolves workspace, handles the `session_start` side-effect event (focus-window capture, never notifies), builds senders from per-agent config, applies `freeze.json` filter, dedupes, sends.
- `internal/notify` — one file per channel implementing `Sender`; `dispatcher.go` dedupes per (agent, session, event, content-hash, sender) via `internal/state`. System notifications are per-OS (`macos.go`, `linux.go`, `windows.go` + build-tagged variants).
- `internal/config` — `~/.agent-notify/config.yaml` schema. New installs start with all agents/channels disabled until the wizard enables them. `Load` unmarshals the YAML *into* `Default()`, so any key absent from a user's file inherits the default automatically — adding a field or an agent needs no change to `Load`. (It previously unmarshalled into a zero-value struct and hand-patched a list of fields; every field missed there silently got the Go zero value instead of its default, which is how `click_to_focus` ended up persisted as `false` for agents added after a user's config was first written.) When a default's *meaning* changes for existing files, bump `currentConfigVersion` and add a version-gated migration in `Load` (see `migrateV1ToV2`).
- `internal/state` — file-backed state in `~/.agent-notify/`: `state.json` (dedupe reservations via cross-process `flock` + atomic writes; reservations are written *before* the send and rolled back on failure so concurrent hook processes can't double-send), `focus.json` (per-session focus window cache keyed by session ID — X11 window IDs on Linux, helper-captured window JSON on macOS/Windows), `freeze.json` (until-timestamp + channel list that the dispatch path filters out without consuming dedupe slots), and an append-only `log` file that hook handlers write to instead of erroring loudly.
- `internal/linuxfocus`, `internal/winfocus`, `internal/notify/macos.go` — click-to-focus: clicking a system notification refocuses the originating terminal/IDE window. Linux uses X11/EWMH window IDs; macOS/Windows use bundled helper binaries and window snapshots captured at `session_start`. macOS precision is controlled by `AGENT_NOTIFY_FOCUS_PRECISION` (`app` default / `window`).
- `internal/i18n` — TUI localization (zh-CN default, en-US); notification text formatting lives separately in `internal/notify/format.go` and is not affected by TUI locale.
- `npx/` — Node launcher (CommonJS, no runtime deps beyond `tar`): version-checks the locally-installed binary against the npm package version, downloads the SHA256-verified release tarball from GitHub Releases, atomically installs into `~/.agent-notify/` (per-process tmp file with PID + random suffix so concurrent first-installs don't collide — issue #38), then `exec`s by absolute path. Never persistently modifies `PATH`. `npm run prepack` syncs the repo README into the package.

## Conventions

- Code comments are predominantly Chinese; match the surrounding file's style.
- ZCode's hook schema is strict — an unknown event name silently drops the entire hooks config, so be careful editing `internal/zcodehooks/settings.go`.
- OpenCode has no native hook system; instead it uses a JS plugin (embedded via `go:embed` in `internal/opencodehooks/plugin_embed.js`, distributed to `~/.agent-notify/opencode-plugin.js`). The plugin path is registered in OpenCode's `opencode.json` `plugin` array (user: `~/.config/opencode/opencode.json`, project: `./opencode.json`). Events: `session.created`→`session_start`, `permission.asked`→`permission_required`, `question.asked`→`input_required`, `session.status`(idle)→`input_required`, `session.idle`→`run_completed`, `session.error`→`run_failed`. Note: OpenCode's `session.next.*` events are internal and never published to plugins — only the documented Session Events reach the plugin. A pending `question.asked` (the `ask` tool's choice form) leaves the session `busy`, so no idle event fires — it must stay explicitly subscribed in the plugin's allowlist; `TestPluginSubscriptionMatchesParser` guards that the JS allowlist and `ParseMessage` stay in sync.
- Hook handlers log failures to the state log file and return nil rather than erroring loudly (an agent's hook must not break the agent). State file corruption (invalid JSON, partial writes) is treated as empty rather than fatal — failing loud here would silently disable all notifications.
- Hook processes must never block the host agent: `internal/state` `AcquireFileLock` is capped at 2 s and every load/save fails open (treats errors as "send anyway"). Better to risk a duplicate notification than to stall the agent.
- DeepSeek Harness has no JSON hook file: it uses a Cordis plugin shipped as a separate npm package (`agent-notify-dsh`), so `internal/dshhooks/settings.go` manages the package (`dsh plugin --profile <p> add ...`) rather than a config file, and the profile is resolved from `DSH_HOME`/`AGENT_NOTIFY_DSH_PROFILE`. The plugin subscribes to the harness's own extension points (the bundled Claude Code hook bridge only recognises `SessionStart` and `Stop`, silently dropping `PermissionRequest`). `dsh print-hooks` emits the install plan for the wizard.
- Antigravity uses named top-level entries in `~/.gemini/config/hooks.json` (user, shared across Antigravity App/CLI/IDE) or `.agents/hooks.json` (project), with camelCase stdin payloads and a strict JSON stdout contract (`{"decision":"allow"}` for `PreToolUse`/`Stop`, `{}` for `SessionStart`). `handle-antigravity-hook` always writes valid JSON to stdout even when skipping events.
- `docs/` is tracked (design docs and logo concepts live there); only `docs/superpowers` is ignored.
- After any code change that affects hook behavior, run the relevant package's tests (e.g. `go test ./internal/agenthooks ./internal/notify`) and use `make local` to push the binary into `~/.agent-notify/` so manual testing picks it up.
