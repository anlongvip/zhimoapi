# 2026-11-16 上游同步交接

## 基线

- 候选分支：`sync/upstream-20261116-final`
- 上游 `main`：`1c63cc8c903630cf16611515d81b9785134daf19`
- 合并提交：`20b9a1d2c7d05b2b3c99ee980bb2777238242eb2`
- 合并基线包含智墨定制分支提交 `40add9c6e`。本机旧的 `feat/manual-invoices` 工作区落后远端 154 个提交，不应用它替代候选分支。

## 本地改动

- 对 provider plugin 的普通请求、WebSocket、模型列表和余额请求校验最终 URL，只接受 HTTP(S)/WebSocket(S)，并拒绝 HTTPS 降级。
- 插件路由表保护 `/invoices` 与 `/invoice-management`，避免插件路由覆盖智墨发票页面。
- 管理请求保留严格同源重定向，同时继承共享客户端的 SSRF 与跳转次数检查；跨源跳转返回原始 3xx，不转发渠道自定义凭据。
- 定制审计确认发票申请与管理、钱包兑换码入口、Telegram 自动注册、登录注册协议条件及真实 Turnstile 均保留。

## 验证

本地 Go 1.27.1 固定使用 `GOTOOLCHAIN=local` 和 `GOWORK=off`：

- `go test ./pkg/jsplugin ./relay/channel/providerplugin -count=1 -timeout=5m` 通过。
- provider plugin 路由回归测试通过：`TestGapsChainedRequests`、`TestGapsUpstreamWebSocket`、`TestGapsConfigAddressesAndURLs`、`TestPluginConverterPath`、`TestProviderChannelServesOnlyItsRoutes`。
- 管理请求重定向回归测试通过：同源跳转、跨源凭据隔离及 origin 比较测试。
- 完整 GitHub CI 尚未运行；本地未构建或发布容器镜像。

## 发布状态与回滚

- 候选改动尚未推送，尚无 PR；`ghcr.io/anlongvip/zhimoapi:manual-invoices` 未由本次同步覆盖，服务器未更新。
- 推送候选后应向 `feat/manual-invoices` 提 PR，等待 GitHub CI 全绿再合并。合并到 `feat/manual-invoices` 会触发 `.github/workflows/zhimoapi-docker.yml` 发布 `manual-invoices` 标签。
- 合并前记录当前镜像的 OCI revision 与 digest；发布后核对新镜像 revision，再指导宝塔更新。需要回滚时可撤销本次同步合并，或重新部署合并前记录的镜像 digest。
