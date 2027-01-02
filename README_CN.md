<!-- SEERCAT-CUSTOM(fork-update) -->
# SeerCat 自维护版部署与迁移

[返回项目首页](README.md) · [下载最新版本](https://github.com/gokele/sub2api/releases/latest) · [查看版本差异](FORK-NOTICE.md)

本指南适用于 Linux amd64（x86_64）。程序已内嵌前端，需要可用的 PostgreSQL 和 Redis。下文以本机反向代理、监听 `127.0.0.1:9987` 为例，已有实例沿用原来的目录与端口。

## 选择安装方式

| 场景 | 操作 |
| --- | --- |
| 新建宝塔 Go 项目 | [下载安装包](#下载与校验)，再[首次初始化](#首次初始化) |
| 从上游或其他构建迁移 | [手动迁移](#手动迁移)，已有数据库和配置无需重新初始化 |
| 已运行 SeerCat 自维护版 | [后台在线更新](#后台在线更新) |

## 下载与校验

在[正式发布页](https://github.com/gokele/sub2api/releases/latest)下载同一版本的 `sub2api_<版本>_linux_amd64.tar.gz` 和 `checksums.txt`。把两个文件放入一个空目录，在该目录执行以下命令。**请在临时目录解压，避免覆盖正在运行的程序。**

```bash
(
  set -eu
  test "$(uname -m)" = x86_64
  sha256sum -c checksums.txt
  set -- sub2api_*_linux_amd64.tar.gz
  test "$#" -eq 1
  test "$(tar -tzf "$1")" = sub2api
  tar -xzf "$1" sub2api
  chmod 755 sub2api
  ./sub2api -version
)
```

正常时校验结果为 `OK`，解压后只增加一个 `sub2api` 文件。如果校验失败，重新下载同一版本的两个附件。校验文件单独发布，旧版校验值不能用于新包。

## 首次初始化

1. 创建专用的 PostgreSQL 数据库和账号，准备好 Redis 的连接信息。为应用建立独立目录，并确保运行用户可以读写该目录。本文以 `/opt/seercat` 为例。
2. 将已校验的 `sub2api` 放入该目录。仅在新实例中运行一次命令行安装向导。

```bash
cd /opt/seercat && DATA_DIR=/opt/seercat ./sub2api -setup
```

3. 按向导填写数据库、Redis、管理员信息和服务端口。若由同机 Nginx 反代，在首次启动服务前检查生成的 `config.yaml`，将现有的 `server` 段调整如下。其他配置保留原值。

```yaml
server:
  host: 127.0.0.1
  port: 9987
  mode: release
```

4. 在宝塔「网站 → Go 项目」中设置下列项目参数，再启动服务。

| 项目 | 示例值 |
| --- | --- |
| 项目执行文件、执行命令 | `/opt/seercat/sub2api` |
| 项目端口 | `9987` |
| 环境变量 | 已有同目录 `config.yaml` 时可选「无」。配置另存时指定 `DATA_DIR` |
| 运行用户 | 有权读取配置、写入数据目录的专用用户 |
| 反向代理目标 | `http://127.0.0.1:9987` |

<!-- SEERCAT-CUSTOM(config-path) -->
从 v0.2.31-seerCat.1 起，未设置 `CONFIG_FILE` 和 `DATA_DIR` 时，程序会优先查找启动路径旁的 `config.yaml`。例如，执行命令为 `/opt/seercat/sub2api` 时，会优先读取 `/opt/seercat/config.yaml`，即使宝塔的工作目录不同。同目录配置存在时，这个目录也用于安装标记、默认日志和插件数据。如果原来使用单独的数据目录，请保留原环境变量。

同目录没有配置时，保留原来的安装检测和配置搜索规则。首次初始化仍建议按上面的命令明确指定存放目录。原来在多个位置保存过配置的实例，升级前请核对要使用的数据库、JWT 密钥和 TOTP 加密密钥。

使用在线更新时，运行用户还需要对可执行文件所在目录有写入权限。宝塔管理进程时，请确认守护功能已开启，避免同一实例被宝塔和 systemd 重复拉起。不要把包含配置和密钥的目录作为公开静态文件目录。

## 手动迁移

1. 备份当前程序、数据库、`config.yaml` 和数据目录，记录原来的运行用户、环境变量和启动参数。需要 Google OAuth 的实例先查看[凭据配置](#google-oauth)。
2. 下载、校验并解压新程序。在维护窗口停止原进程，只替换可执行文件，保留原文件名、所有者及执行权限。
3. 使用原来的启动方式和数据目录启动。保留已有的 JWT 密钥与 TOTP 加密密钥。若出现首次安装向导，请先检查 `DATA_DIR` 和配置读取权限，避免再次初始化。
4. 验证服务和实际运行版本，确认账号、余额、分组等数据正常。

## Google OAuth

使用下列授权渠道时，在运行环境中成对设置客户端 ID 和密钥。只使用 OpenAI 的实例无需配置这些变量。

| 渠道 | 客户端 ID | 客户端密钥 |
| --- | --- | --- |
| Gemini Code Assist、Google One | `GEMINI_CLI_OAUTH_CLIENT_ID` | `GEMINI_CLI_OAUTH_CLIENT_SECRET` |
| Antigravity | `ANTIGRAVITY_OAUTH_CLIENT_ID` | `ANTIGRAVITY_OAUTH_CLIENT_SECRET` |

AI Studio 沿用 `GEMINI_OAUTH_CLIENT_ID` 和 `GEMINI_OAUTH_CLIENT_SECRET`。刷新旧令牌需要原客户端的凭据，更换客户端后请重新授权。切勿在仓库、工单或截图中公开密钥。

## 后台在线更新

<!-- SEERCAT-CUSTOM(fork-update) -->
从 `v0.2.34-seerCat.4` 升级到 [v0.2.35-seerCat.1](docs/releases/v0.2.35-seerCat.1.md) 没有新增迁移，无需修改 `config.yaml`。升级前请核对批量生图的分组白名单、渠道限制与按张定价，以及 Gemini Flash 模型使用的价格表。绑定账号或关闭 Antigravity 混合调度时，如遇 `ACCOUNT_GROUP_PLATFORM_MISMATCH`，请检查目标分组与账号平台是否兼容。

<!-- SEERCAT-CUSTOM(model-quality) -->
从 .3 升级至 [v0.2.34-seerCat.4](docs/releases/v0.2.34-seerCat.4.md) 无需数据库迁移或配置修改。时间线默认按浏览器本地日期汇总，切换「按小时」会自动跳过当前页没有作品的时段。显示方式不改变执行频率。已有任务如需改为一天一次，请在「模型质量检测 → 定时任务」编辑原计划，选择「每天」，核对执行时区、时间和启用状态后确认保存。

<!-- SEERCAT-CUSTOM(model-quality) -->
升级至 [v0.2.34-seerCat.3](docs/releases/v0.2.34-seerCat.3.md) 时请先备份数据库、配置、数据目录和原程序。新版本启动时自动执行迁移 257，增加样本启动时间、预估输出 Token 和作品删除标记。升级前已提交的任务保留原检测范围，如需缩小范围，请在升级前取消旧任务。已有分组定时计划从下一次触发起每轮只检测首个账号一次。需要检测多个账号时改用「批量账号」。无需修改 `config.yaml`。

用户端分组时间线仍默认关闭。开启后，有权查看作品的用户可以取得原始 HTML。管理员卡片、用户时间线和放大预览都用同源的 `/api/v1/model-quality/player` 加载空播放器，作品通过已鉴权的接口单独获取。请勿缓存检测接口，避免在反向代理中向播放器额外添加禁止同源嵌入的响应头或改写页面脚本。作品的内联脚本可以运行，外部脚本和联网请求受限。首次升级后如果仍看到旧版静态提示，请刷新页面。

升级至 [v0.2.34-seerCat.2](docs/releases/v0.2.34-seerCat.2.md) 前，请先备份 PostgreSQL、配置、数据目录和原程序。启动时自动执行迁移 256，创建检测任务、结果、展示行、开关和计划表。无需新增配置、进程或系统定时任务。用户端展示和新建定时任务默认关闭。

检测记录按创建时间保留 7 天。到期即停止提供查询，服务启动时和运行期间每 5 分钟清理到期数据。自行下载的 HTML 和数据库备份按你的备份策略管理。若使用反向代理，请保持管理接口不缓存，并让 SSE 事件及时转发。页面断开不取消任务，如需停止请在「模型质量检测」中取消。

<!-- SEERCAT-CUSTOM(fork-update) -->
升级到 [v0.2.34-seerCat.1](docs/releases/v0.2.34-seerCat.1.md) 前，请备份数据库、程序、数据目录和配置。迁移 255 会补建缺失的告警静默表和索引。若客户端对 503 自动重试，请留意渠道禁用的模型现在返回 404（`model_not_found`）。请核对渠道配置或更换模型。

OpenAI 的 `invalid_prompt` 预检拒绝不再计入自动封号次数。带有明确安全策略提示的此类拒绝只留记录。其他非生图 OpenAI 安全拒绝默认仍计入自动封号次数。如需只留记录，可开启「上游安全拒绝 / 护栏策略不计入封号次数」。此开关也适用于网络安全策略和 Claude 护栏。

点击管理后台的版本号，检查更新，阅读本版变更。备份后确认安装，再点击重启。更新程序会从 `gokele/sub2api` 下载安装包并校验 SHA-256，旧程序保存在同目录的 `sub2api.backup`。

从 v0.2.30 及更早版本首次升级时，旧进程会退出，需要进程管理器重新拉起。若宝塔显示已停止，请先确认端口没有其他进程占用，再从原 Go 项目启动。

新版在 Linux 默认使用常驻主进程和工作进程。热重载时，主进程等待新工作进程就绪，再让旧进程处理完已有请求。两代工作进程会短暂并存。旧连接的等待上限由 `server.graceful_reload_timeout_seconds` 控制，默认 600 秒。设置 `SUB2API_NO_SUPERVISOR=1` 并完整重启可回到单进程模式。切换模式、回退到旧版本或直接在宝塔停止项目时，长连接可能中断。

## 验证与回滚

在服务器本机使用实际端口检查运行中的服务。

```bash
curl -fsS http://127.0.0.1:9987/health
curl -fsS http://127.0.0.1:9987/api/v1/settings/public | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["version"])'
```

健康检查应返回 `{"status":"ok"}`。第二条命令需要 Python 3，显示提供响应的进程版本。也可直接查看管理后台版本号。`./sub2api -version` 只显示磁盘文件的版本。

回滚前核对旧版本与当前数据库结构是否兼容。后台可选历史版本时，按提示回退并重启。也可在维护窗口停止服务，恢复已备份的可执行文件后再启动。程序回滚不会自动撤销数据库迁移。

---

基于 [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) · [修改说明](FORK-NOTICE.md) · [LGPL v3.0 或更高版本](LICENSE) · [GPL v3 全文](LICENSE-GPL-3.0)

Copyright (c) 2026 Wesley Liddick
