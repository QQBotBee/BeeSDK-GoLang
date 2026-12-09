# Repository Guidelines

## Project Structure & Module Organization

This is a Go (go-legacy-win7 1.27.3-1) Bee plugin SDK/template for Windows. Primary plugin work happens in `plugin_main.go`, which defines plugin metadata, lifecycle hooks, and message handlers. `bee_sdk.go` contains the Bee API wrapper, event constants, and IPC client. `settings.go` contains the native Windows settings window. Low-level runtime and build support live in `other/`: the C Bee shell, export definition file, worker runtime, and build metadata generator. Project docs are in `docs/`; generated `build/` and `temp/` outputs should not be committed.

## Build, Test, and Development Commands

- `other\bee-go.bat test ./...`: runs all Go package tests and is the baseline local check.
- `other\bee-go.bat vet ./...`: runs Go static analysis before submitting shared changes.
- `build.bat`: builds the Windows 32-bit plugin DLL using Go and Zig.
- `build.bat MyPlugin.dll`: builds the DLL with an explicit output name.

The build expects Windows CMD, Windows PowerShell, and Zig in `PATH`, and produces `build\<plugin-name>.dll`. The Go toolchain is pinned to the go-legacy-win7 1.27.3-1 fork (https://github.com/thongtech/go-legacy-win7), never the official Go or any `go.exe` in `PATH`. `other/go_env.bat` downloads the release ZIP into `.toolchain/`, verifies its pinned SHA-256, and sets `GOROOT`, `GOTOOLCHAIN=local` and `GOWORK=off`. Run every Go command through `other\bee-go.bat` so tests and vet use the same toolchain. Do not switch to the official Go or change the fork version without updating the hashes in `other/go_toolchain.ps1`: compatibility with Windows 7 and Windows Server 2012 R2 requires this fork. The fork reports the same `go version` as upstream, so `build.bat` also checks the worker PE subsystem version (6.1 for the fork, 10.0 for official Go) before embedding it. `go.mod` declares `go 1.27.3` (Go 1.27.3 language semantics); it does not select the compiler, and must not gain a `toolchain` line.

## Coding Style & Naming Conventions

Use standard Go formatting: run `gofmt` on changed `.go` files and keep package-level names clear and idiomatic. Keep business logic in `plugin_main.go` unless it becomes large enough to justify a focused helper file. Use descriptive handler names that match Bee callback concepts, such as `onGroupMessage` or `onSettings`. Preserve Windows/386 assumptions and do not move Go runtime code into the Bee DLL.

## Bee SDK Parameter Conventions

- In the Easy Language SDK, `机器人` means the entire robot context text supplied to the event callback. In Go this is `robotJSON`. Keep the callback text verbatim and let the SDK supply it internally when required, including opcodes 103, 104, and 106. Do not reconstruct it with `json.Marshal`.
- `机器人ID` means the robot's identifier. Keep passing the ID where the source requires it. Verify the Easy Language parameter and command for each interface before changing any Go argument named `robotID`.
- If the callback has no `plugin_id`, use the plugin ID received during Bee initialization. The C bridge preserves that initialization context across Worker restarts. Keep the callback's original text unchanged.
- Omitted optional Easy Language integers default to `0`, and omitted optional logical parameters default to false. Apply any explicit per-interface defaults in the source first.

## Forwarding Bee Text

Pass text received from Bee directly to the send API. Preserve literal `\uXXXX` sequences in mixed text such as `\uD83D\uDE04你好`. Bee interprets them during message processing. Manually unescaping those sequences or adding backslashes can produce garbled text. Use the normal JSON serializer when building structured payloads. [AI development guide](docs/AI开发指南.md#转发框架文本)

## Bee Markdown Image Dimensions

When generating Bee Markdown, use `![#宽px #高px](图片地址)` to set an image's display size. Put the width first and the height second, separated by one space, as in `![#320px #180px](https://example.com/image.png)`. Pass the markup in `content` for `Send*MarkdownEx` or in `MarkdownMessage.Native` for `Send*Markdown`. [AI development guide](docs/AI开发指南.md#markdown-图片显示尺寸)

## Passive Replies After Button Clicks

When a user sends message A and the plugin replies with button card B, store A's `messageID` in `Button.Data` with the action. `BuildKeyboard` writes it to `action.data`, and the click callback returns it in `button_data`. Acknowledge the click with its `event_id`. For a chat reply based on A, copy the current callback's `RobotContext`, set `MessageID` to A's recovered ID, clear `EventID`, and send with `active=false`. The send receipt for B and the callback's card message ID both identify B. [AI development guide](docs/AI开发指南.md#按钮点击后的被动回复)

When a click sends another button card, acknowledge this click, then copy this callback's `RobotContext`, explicitly set `MessageID` to `""`, set `EventID` to this click's event ID, and send with `active=false`. Repeat with the new event ID on each click. Each send uses only the current click's event ID as its reply credential. [Continuous button callbacks](docs/AI开发指南.md#连续按钮回调)

## Testing Guidelines

Add tests as `*_test.go` files next to the code under test. Prefer table-driven tests for parsing, message handling helpers, and SDK behavior. `other\bee-go.bat test ./...` should pass before every PR. Full plugin lifecycle, message callbacks, settings windows, worker shutdown, and DLL unload stability still require verification in a real Bee environment.

## Commit & Pull Request Guidelines

The current Git history is minimal, so use concise imperative commit subjects, for example `feat: add group reply helper` or `fix: preserve GBK export encoding`. PRs should include a short description, testing performed, Bee runtime verification when relevant, and screenshots for settings-window changes.

## Security & Configuration Tips

Keep `build.bat` and `other/BeePlugin.def` in their required encodings; `.gitattributes` marks them binary to prevent line-ending or encoding damage. Store plugin data through `GetAppDataDir()` rather than beside the DLL or in temporary plugin directories.
