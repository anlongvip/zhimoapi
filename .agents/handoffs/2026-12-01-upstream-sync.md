# 2026-12-01 上游同步交接

## 基线

- 定制基线：`sync/upstream-20261116-final`，提交 `31b9258691a648b01655aab25ac5dd46a6047467`。
- 上游：`QuantumNous/new-api` 的 `main`，提交 `04dfcbb71`（`v1.0.0-rc.52`）。本次合入 36 个上游提交。
- 候选提交：`39bd50d23`，分支 `sync/upstream-20261201`。

## 冲突与定制保留

- 合并冲突涉及 `pkg/jsplugin/routing.go` 和 7 个前端 locale JSON 文件。
- 插件代码拆分后，发票路径保留规则移至 `pkg/jsplugin/host.go`；`pluginkit.NewAPIReservedKeys` 同时包含 `invoices` 与 `invoice-management`。
- 合并两边新增的 locale 键，采用上游对缓存术语的更新；运行 `web/scripts/sync-i18n.mjs` 整理并报告缺失翻译。
- provider plugin 测试适配 `ChannelRelayConfig(config, toggles)` 新签名。
- 发票申请/管理、钱包兑换码、Telegram 自动注册、登录注册协议和真实 Turnstile 实现均未被上游差异覆盖。既有 Vinted 未提交工作留在原检出，未带入本次同步。

## 验证

- `go test ./pkg/jsplugin ./relay/channel/providerplugin` 通过。
- 路由保留键、provider route 及 URL 跳转定向回归通过；`pluginkit`、`relaykit`、`tokenkit` 各自模块测试通过。
- Go 1.26.10 下根模块 `go vet ./...`、`go build ./...` 通过；`pluginkit` 的 vet/build 通过。
- Windows 下完整 `go test ./...` 受 3 个本机限制影响：`TestAuditDatabaseMatrix` 和 `TestAccessAndPanicLogsFollowLogRotation` 清理临时文件时仍有句柄打开；`TestGetBody_HTTP2CannotRetryWithoutGetBody` 收到 `wsarecv` 连接中止。排除前两项重跑后仍只有 HTTP/2 用例失败。GitHub Linux CI 尚待验证。
- `bun install --frozen-lockfile`、`bun run build` 通过；Vitest 244 个文件、2939 个测试全部通过。当前 Bun 1.4.2 不支持项目脚本调用的 `bun check`；CI 配置使用 Bun 1.4.4，前端类型检查尚待 CI。

## 发布状态

- 候选分支 `sync/upstream-20261201` 已推送；PR #15 已向 `feat/manual-invoices` 提交，GitHub CI 待完成。
- CI 全绿后再合并，并核对 `manual-invoices` 镜像 revision 与本次合并提交一致。
- 生产服务未更新。
