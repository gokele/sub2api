# Sub2API · SeerCat 自维护版

本仓库由 [gokele](https://github.com/gokele/sub2api) 维护，基于 [Wei-Shaw/sub2api v0.2.29](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.29)。上游提交为 [b0d971761](https://github.com/Wei-Shaw/sub2api/commit/b0d97176144fddc6e860a011bb43e10397650165)。首次导入源码快照时已移除内置 Google OAuth 客户端凭据，保留原作者署名及许可证。原项目版权归各自权利人所有，修改沿用原许可，见 [LICENSE](LICENSE) 和 [GPL v3 全文](LICENSE-GPL-3.0)。

## 2026-12-16 · v0.2.29-seerCat.1

### 按账号兼容 GPT-6.3 Astra

在「账号管理 → 新增或编辑 OpenAI 账号」中，找到「自动透传」下方的「GPT-6.3 Astra 持久推理兼容」。仅在上游明确要求把 Codex 的 `disabled` 写成 `persistent` 时打开。普通 API Key 和 OAuth 账号均可配置，默认关闭。保存后用新请求验证，已有 WebSocket 连接请重连。

- 以实际出站模型为准，包括上游识别的 GPT-6.3 Astra 日期快照。分组的降档和拒绝策略优先。
- 仅改写匹配的推理强度与当前生效的会话配置更新。保留旧模型、普通消息、工具参数、过往已失效的配置和其他推理档位。
- 关闭开关即可撤销。仅凭 `invalid_prompt` 无法确认上游要求此转换。

### 使用 Google OAuth 的部署

如使用下列渠道，请在升级前为 Sub2API 进程配置对应的环境变量。宝塔可在 Go 项目的「环境变量 → 指定变量」中逐行填写，重启后生效。只使用 OpenAI 时可跳过。

| 授权渠道 | 客户端 ID | 客户端密钥 |
| --- | --- | --- |
| Gemini Code Assist、Google One | `GEMINI_CLI_OAUTH_CLIENT_ID` | `GEMINI_CLI_OAUTH_CLIENT_SECRET` |
| Antigravity | `ANTIGRAVITY_OAUTH_CLIENT_ID` | `ANTIGRAVITY_OAUTH_CLIENT_SECRET` |

刷新已有令牌需要与授权时相同的客户端。更换客户端后需要重新授权。AI Studio 沿用原有配置。禁止将凭据提交到仓库。

### Linux amd64 更新

从[本仓库的正式发布页](https://github.com/gokele/sub2api/releases/latest)下载 Linux amd64 压缩包和独立附件 `checksums.txt`，在同一目录用 `sha256sum -c checksums.txt` 校验。压缩包内只有根目录下的可执行文件 `sub2api`，已嵌入前端。

从官方版首次迁移时，先备份当前二进制、配置和数据库。在维护窗口停止原进程，只替换可执行文件，保留原路径、权限、启动参数和数据目录。启动后核对版本并检查业务。宝塔现有 Go 项目无需再运行 systemd 安装脚本。

后续从管理后台的版本入口检查更新，确认安装并重启。回滚前核对数据库迁移兼容性。应用只查询本仓库的正式发布，不会直接安装上游版本。首次发布时还没有历史版本可选，请保留旧二进制。

## Maintenance

This modified distribution is based on [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api). Changes dated 2026-12-16 add an opt-in per-account GPT-6.3 Astra compatibility switch, direct Linux amd64 updates to this repository and require runtime credentials for Gemini CLI and Antigravity OAuth. Original notices and licensing are retained. See [maintenance rules](AGENTS.md) before syncing a new upstream release.
