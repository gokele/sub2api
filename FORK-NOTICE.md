# Sub2API · SeerCat 自维护版

本仓库由 [gokele](https://github.com/gokele/sub2api) 维护，基于 [Wei-Shaw/sub2api v0.2.35](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.35)。上游提交为 [ec1dc6514](https://github.com/Wei-Shaw/sub2api/commit/ec1dc65149d03e2d202f1f889051b97a736965c6)。首次导入源码快照时已移除内置 Google OAuth 客户端凭据，保留原作者署名及许可证。原项目版权归各自权利人所有，修改沿用原许可，见 [LICENSE](LICENSE) 和 [GPL v3 全文](LICENSE-GPL-3.0)。

<!-- SEERCAT-CUSTOM(fork-update) SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(gpt63-persistent) -->
## 2027-01-02 · v0.2.35-seerCat.1 · 同步上游 v0.2.35

从 [v0.2.34](https://github.com/Wei-Shaw/sub2api/commit/73c6954c498473e98a166d2143d5653dae8458d3) 同步到 [v0.2.35](https://github.com/Wei-Shaw/sub2api/commit/ec1dc65149d03e2d202f1f889051b97a736965c6)。上一份 Linux amd64 安装包见 [v0.2.34-seerCat.4](https://github.com/gokele/sub2api/releases/tag/v0.2.34-seerCat.4)。

- 两个正式标签间共新增 16 个文件、修改 64 个文件。完整应用差异，只有 `backend/cmd/server/VERSION` 使用自维护版号。补丁预检无冲突，复核 11 个与二开共改的文件，保留原有增删内容。
- 渠道状态页加入近 24 小时可用率排序。同步分组平台校验、批量生图模型权限与计价、Gemini Flash 价格、OpenAI 兼容、分页导出和搜索修复。没有新增数据库迁移。
- 保留鹈鹕检测和时间线、持久推理转换、OAuth 环境变量、同目录配置、主题、SEO 和自有在线更新源。详见[复核方法](AGENTS.md)和[升级说明](docs/releases/v0.2.35-seerCat.1.md)。

<!-- SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(fork-update) -->
## 2026-12-31 · v0.2.34-seerCat.4 · 模型质量时间线

沿用 [Wei-Shaw/sub2api v0.2.34](https://github.com/Wei-Shaw/sub2api/commit/73c6954c498473e98a166d2143d5653dae8458d3)，上一份 Linux amd64 安装包见 [v0.2.34-seerCat.3](https://github.com/gokele/sub2api/releases/tag/v0.2.34-seerCat.3)。

- 分组、账号及用户时间线默认按浏览器当地日期展示今天和前六天的动画。同一天有多张时先显示最新作品，可在缩略图和放大预览中切换。
- 按小时查看时合并当前页各行有作品的小时，跳过整列为空的时段。保留旧客户端查询方式、权限、作品隔离和按创建时间计算的 168 小时保留期。
- 保留已有定时任务与执行频率，无新迁移。复核方法见[维护规则](AGENTS.md)，操作步骤见[中文发布说明](docs/releases/v0.2.34-seerCat.4.md)。

<!-- SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(fork-update) -->
## 2026-12-31 · v0.2.34-seerCat.3 · 原始 HTML 动画、作品删除与实时进度

继续基于 [Wei-Shaw/sub2api v0.2.34](https://github.com/Wei-Shaw/sub2api/commit/73c6954c498473e98a166d2143d5653dae8458d3)，上一份 Linux amd64 安装包见 [v0.2.34-seerCat.2](https://github.com/gokele/sub2api/releases/tag/v0.2.34-seerCat.2)。

- 管理员按分组检测时，每次只向账号列表默认排序的首个账号发送一次请求。试算显示账号，确认前首位发生变化要重新核对。定时计划在触发时选取首位，单账号与批量模式保持原规则。
- 在检测卡片显示计时与已接收的 Token。进度通过原有事件流和轮询更新，按样本分别统计，超时提示区分是否收到文本。固定提示词、5 分钟总时限、客户计费与用户端展示权限保持原样。
- 检测卡片、分组和账号时间线、放大及对比视图在隔离框内自动运行作品原始 HTML。授权查看者可获取源码。旧接口默认保留只返回清洗后 SVG 的行为。管理员可单独删除作品、源码和评级，并保留检测耗时和用量。
- 新增迁移 257，保存开始时间、文本估算值和删除标记。保留既有迁移、旧记录和上游实际用量。复核方式见[维护规则](AGENTS.md)，升级注意事项见[中文发布说明](docs/releases/v0.2.34-seerCat.3.md)。

<!-- SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(fork-update) -->
## 2026-12-31 · v0.2.34-seerCat.2 · 模型质量检测与分组时间线

上游基线仍为 [v0.2.34](https://github.com/Wei-Shaw/sub2api/commit/73c6954c498473e98a166d2143d5653dae8458d3)。上一份 Linux amd64 安装包见 [v0.2.34-seerCat.1](https://github.com/gokele/sub2api/releases/tag/v0.2.34-seerCat.1)。

- 管理员可用同一条提示词检测单账号、分组或一批账号。服务端保存任务并执行手动或定时检测，提供进度、取消、预览、对比、人工评价和筛选。
- 增加分组和账号时间线，支持管理展示行和移除作品。用户端默认关闭，只向已登录且有权使用该分组的用户提供对应分组的动画预览。
- 迁移 256 增加独立数据表，检测历史、源码、动画和人工评级从任务创建起保留 168 小时。计划和展示设置独立保存。验证方法见[维护规则](AGENTS.md)，操作步骤见[本版发布说明](docs/releases/v0.2.34-seerCat.2.md)。

<!-- SEERCAT-CUSTOM(fork-update) SEERCAT-CUSTOM(gpt63-persistent) -->
## 2026-12-31 · v0.2.34-seerCat.1 · 同步上游 v0.2.34

从 [v0.2.33](https://github.com/Wei-Shaw/sub2api/commit/efc24fdc0bc22376cb0c5652960c4637269155b9) 同步到 [v0.2.34](https://github.com/Wei-Shaw/sub2api/commit/73c6954c498473e98a166d2143d5653dae8458d3)。上一份 Linux amd64 安装包为 [v0.2.33-seerCat.1](https://github.com/gokele/sub2api/releases/tag/v0.2.33-seerCat.1)。上游新增 12 个文件、修改 102 个文件。网关状态码、风控变化和数据库迁移 255 见[中文发布说明](docs/releases/v0.2.34-seerCat.1.md)。

- 经维护者确认，`README.md`、`README_CN.md`、`README_JA.md` 保留自有文档和原作者署名，不加入 VoyageAge 与 KFCHost 两条推广。上游新增的三张图片照常同步。
- `openai_ws_forwarder_ingress.go` 与 `openai_ws_v2_passthrough_adapter.go` 合入首轮连接失败时的切号处理，保留 GPT-6.3 按账号转换和分组策略。中英文 `admin/accounts.ts` 同步测试模型提示，保留持久推理开关文案。
- 保留同目录配置、轨道中继站主题、SEO、自有更新源和通过环境变量提供的 OAuth 凭据。复核方式见[维护规则](AGENTS.md)。

<!-- SEERCAT-CUSTOM(gpt63-persistent) SEERCAT-CUSTOM(fork-update) SEERCAT-CUSTOM(oauth-env) SEERCAT-CUSTOM(seo) -->
## 2026-12-27 · v0.2.33-seerCat.1 · 同步上游 v0.2.33

从 [v0.2.32](https://github.com/Wei-Shaw/sub2api/commit/998890b2d8841464191cea06a297b27d39adb2f6) 同步到 [v0.2.33](https://github.com/Wei-Shaw/sub2api/commit/efc24fdc0bc22376cb0c5652960c4637269155b9)。上一份 Linux amd64 安装包为 [v0.2.32-seerCat.2](https://github.com/gokele/sub2api/releases/tag/v0.2.32-seerCat.2)。本次核对上游新增 59 个文件和修改 269 个文件。迁移 254 允许记录 8K 图片用量。风控、搜索并发和计费变化详见[中文发布说明](docs/releases/v0.2.33-seerCat.1.md)。

经维护者确认，七个无法直接应用补丁的文件按以下方式处理。

- `README.md`、`README_CN.md`、`README_JA.md` 保留 SeerCat 文档与署名，未添加上游新增的两条赞助广告。三份新增图片资源照常同步。
- `openai_gateway_forward.go`、`openai_gateway_passthrough.go` 合入账号历史清理、失效密文隔离和重试限制。保留压缩换模型后根据当前出站内容重新进行推理转换、分组检查和诊断。跨主机重试的次数限制与压缩切换记录分开处理。
- `openai_gateway_request_body.go`、`openai_reasoning_effort_policy.go` 采用新版 Persistent 用量展示和分组策略，保留按账号转换开关。同步适配 `gateway_forward_as_responses.go` 的用量提取，确保转换后的当前轮不会被历史配置覆盖。用量显示与出站转换开关各自独立。

保留同目录配置、轨道中继站、首页 SEO、自有更新源和环境变量提供的 OAuth 凭据。复核方法见[维护规则](AGENTS.md)。

<!-- SEERCAT-CUSTOM(gpt63-persistent) SEERCAT-CUSTOM(fork-update) -->
## 2026-12-22 · v0.2.32-seerCat.2 · 修复上下文压缩切换模型后的推理参数

沿用上游 [v0.2.32](https://github.com/Wei-Shaw/sub2api/commit/998890b2d8841464191cea06a297b27d39adb2f6)。上一份 Linux amd64 安装包为 [v0.2.32-seerCat.1](https://github.com/gokele/sub2api/releases/tag/v0.2.32-seerCat.1)。配置、数据库和兼容开关默认值保持不变。详见[中文发布说明](docs/releases/v0.2.32-seerCat.2.md)。

- OpenAI 普通转发和自动透传都从已清理的压缩请求生成本次出站内容。切换模型后重新检查分组上限和账号兼容开关，避免沿用上一轮转换结果或重新发送上游已拒绝的字段。
- 分开记录两次尝试的诊断信息。用量记录采用最后一次出站的推理强度，普通转发同步更新首个输出的超时设置，避免把第一次失败响应的模型记为最终模型。
- 按[维护规则](AGENTS.md)运行压缩重试回归测试，核对 HTTP、SSE、缓冲 SSE、API Key、OAuth、降档和拒绝策略以及多轮配置更新。

<!-- SEERCAT-CUSTOM(gpt63-persistent) SEERCAT-CUSTOM(fork-update) -->
## 2026-12-22 · v0.2.32-seerCat.1 · Claude 5.6、Codex 重试与用量分页

从 [v0.2.31](https://github.com/Wei-Shaw/sub2api/commit/eb78a3370021d777dba47b3c5774e8165c49eea3) 同步到 [v0.2.32](https://github.com/Wei-Shaw/sub2api/commit/998890b2d8841464191cea06a297b27d39adb2f6)。上一份 Linux amd64 安装包为 [v0.2.31-seerCat.1](https://github.com/gokele/sub2api/releases/tag/v0.2.31-seerCat.1)。本次没有新增数据库迁移。Claude 5.6 预设、组合分组错误规则、兜底价格与 MiniMax 白名单见[中文发布说明](docs/releases/v0.2.32-seerCat.1.md)。

- 在 OpenAI HTTP 透传路径保留每次上游尝试的实际模型记录与 GPT-6.3 转换诊断。补充 `TestGPT63PersistentPassthroughMaxToolCallsRetry`，验证上游拒绝工具调用次数限制后能删除该参数，第二次请求仍按账号设置发送推理强度，诊断不包含提示词或密钥。
- 同步后台用量分页、用户余额和会话刷新修复。核对组合分组未匹配自定义规则时的默认行为。保留现有首页、登录页、同目录配置优先级、OAuth 环境凭据和自有更新源。
- 按[维护规则](AGENTS.md)验证前后端、临时 PostgreSQL 的快速分页和 Redis 调度缓存。构建后验证嵌入首页、安装包文件清单与校验值，再用本版和上一版的更新客户端核对发布结果。

<!-- SEERCAT-CUSTOM(config-path) SEERCAT-CUSTOM(fork-update) SEERCAT-CUSTOM(gpt63-persistent) SEERCAT-CUSTOM(seo) -->
## 2026-12-21 · v0.2.31-seerCat.1 · 同步热升级与同目录配置

从 [v0.2.30](https://github.com/Wei-Shaw/sub2api/commit/bbdd6de93857a7c3c1a678488f9a963ba4406896) 同步到 [v0.2.31](https://github.com/Wei-Shaw/sub2api/commit/eb78a3370021d777dba47b3c5774e8165c49eea3)。上一份 Linux amd64 安装包为 [v0.2.30-seerCat.3](https://github.com/gokele/sub2api/releases/tag/v0.2.30-seerCat.3)。首次切换到新版需要普通重启。新增迁移 253，为分组增加可空的 8K 图片单价。详见[中文发布说明](docs/releases/v0.2.31-seerCat.1.md)。

- 当未指定配置文件和数据目录时，在安装检查和主进程绑定端口前自动选择启动程序旁已有的 `config.yaml`。工作进程继承相同路径，宝塔可沿用可执行文件的绝对路径作为启动命令。
- 合并上游进程热重载、二进制预检和后台重启轮询。保留自有版本比较、下载源与校验规则。安装脚本先验证下载，再替换备份和程序，避免覆盖仍在运行的文件。
- 保留 GPT-6.3 兼容、OAuth 环境凭据、轨道中继站和首页 SEO。新增视频读取请求的推理强度测试，复核缺失前端资源的 404 响应和首页缓存隔离。
- 验证步骤见[维护规则](AGENTS.md)。在隔离的 PostgreSQL 和 Redis 上检查 253 迁移、原有定价、批量修改和调度缓存。发布后核对前一版与本版的在线更新结果及安装包 SHA-256。

<!-- SEERCAT-CUSTOM(seo) SEERCAT-CUSTOM(ui-theme) SEERCAT-CUSTOM(fork-update) -->
## 2026-12-20 · v0.2.30-seerCat.3 · 首页搜索与分享、登录双栏

沿用上游正式版 [v0.2.30](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.30) 的提交 [bbdd6de93](https://github.com/Wei-Shaw/sub2api/commit/bbdd6de93857a7c3c1a678488f9a963ba4406896)。上一版为 [v0.2.30-seerCat.2](https://github.com/gokele/sub2api/releases/tag/v0.2.30-seerCat.2)。本次没有新增数据库迁移。详见[中文发布说明](docs/releases/v0.2.30-seerCat.3.md)。

- 登录、注册、找回和重置密码在桌面上采用左右分栏，手机上按单列显示。默认图标换成星轨 S，保留管理员上传的站点图标。
- 公开首页的首份 HTML 包含站点摘要、分享信息和结构化数据。服务端根据前端地址生成规范网址和站点地图。首页和其他页面的缓存分开，后台模式不提供可索引的首页。
- 按[维护规则](AGENTS.md)中的 `ui-theme`、`seo` 和 `fork-update` 复核。构建后运行嵌入式 Web 测试，检查登录与首页之间的跳转、手机端验证码、缓存隔离和前后版本的更新提示。

<!-- SEERCAT-CUSTOM(ui-theme) -->
## 2026-12-20 · v0.2.30-seerCat.2 · 轨道中继站

本版沿用上游正式版 [v0.2.30](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.30) 的提交 [bbdd6de93](https://github.com/Wei-Shaw/sub2api/commit/bbdd6de93857a7c3c1a678488f9a963ba4406896)。本次更新仅涉及主题、测试、版本和文档，无需数据库迁移。详见[中文发布说明](docs/releases/v0.2.30-seerCat.2.md)。

默认首页和登录类页面使用轨道中继站、星盘和地面天线。首页星盘可以接收电台消息，密码框聚焦时光圈随显示状态变化，展开常见问题时天线会回应。同步时按[维护规则](AGENTS.md)的 `ui-theme` 项检查桌面和手机布局、键盘操作与减少动态效果。站点图标仍由后台配置。

<!-- SEERCAT-CUSTOM(fork-update) -->
## 2026-12-17 · v0.2.30-seerCat.1

从上游正式版 `v0.2.29`（`b0d971761`）同步到 `v0.2.30`（`bbdd6de93`）。上一份 Linux amd64 单文件包为 [v0.2.29-seerCat.3](https://github.com/gokele/sub2api/releases/tag/v0.2.29-seerCat.3)。本次没有新增数据库迁移。新功能、默认值和升级注意事项见[本版说明](docs/releases/v0.2.30-seerCat.1.md)。

- **推理档位记录**。GPT-6.3 当前轮转换为 `persistent` 时，用量记录不再回退到历史或顶层固定档位。分组上限与拒绝规则沿用原策略，账号兼容开关默认关闭。
- **账号与调度**。批量编辑和调度缓存分别保留 GPT-6.3 兼容开关与 Codex 视频读取设置。把视频设置恢复为继承时，保留原有兼容开关。
- **首页与更新**。保留“太空补给站”首页和登录页，中英文新手教程补充了组合分组导入 CC Switch 时的客户端选择。继续使用本仓库更新源和环境变量提供的 OAuth 凭据。
- **验证方法**。运行 [维护规则](AGENTS.md) 中的检查和完整前端测试。在隔离的 PostgreSQL 和 Redis 中运行账号批量更新与调度快照集成测试。发布后用前一版和当前版的检查更新逻辑核对 GitHub 正式版及安装包。

## 2026-12-16 · 文档与发布方式

GitHub 首页和发布说明使用简体中文。自维护版在本地测试、打包后上传到 [gokele/sub2api](https://github.com/gokele/sub2api/releases)，GitHub Actions 已停用。详见[本地发布指南](DEV_GUIDE.md)。本次文档调整保留既有版本号、安装包和校验值。

## 2026-12-16 · v0.2.29-seerCat.3

### 首页和登录类页面换成“太空补给站”

- 影响范围：默认首页、登录、注册、找回密码、重设密码，以及这几个页面之间的跳转动画。后台页面、接口、数据库和配置项没有变化。
- 首页新增新手教程和常见问题。接口地址优先使用后台设置的 API 地址，没有设置时使用当前域名。后台隐藏 CCS 导入按钮时，教程里不显示 CC Switch。
- 已设置自定义首页或精简首页的站点，首页保持原样。站点名、图标、副标题、文档链接、注册开关和模型广场开关仍按后台设置显示。
- 验证：运行前端检查、`bash tools/check-seercat.sh` 和后端单元测试，用模拟接口检查电脑宽度和手机宽度。入口与复核项见[维护规则](AGENTS.md)中的 `ui-theme`。

## 2026-12-16 · v0.2.29-seerCat.2

### 批量设置 GPT-6.3 Astra 持久推理兼容

在「账号管理」筛选 OpenAI，再选择本次修改的范围。

- 只改指定账号时，勾选账号，点击「批量编辑账号」。
- 要改符合当前筛选条件的全部账号时，点击「批量更新」。这个入口也会包含其他页面的匹配账号，请核对预览数量。

在「GPT-6.3 Astra 持久推理兼容」选择「开启」或「关闭」，再提交。默认「保持不变」。只有普通 OpenAI OAuth 和 API Key 账号支持该设置。遇到影子账号、其他不支持的类型或不存在的账号，服务端会在写入前拒绝这批修改。调度快照保留这个开关，更新后请等待缓存刷新，用新请求验证。已有 WebSocket 连接请重连。

### 如何核对推理强度

在「运维监控 → 错误详情 → 诊断载荷 → 上游事件」中查找 `gpt63_persistent`。适用于升级后 GPT-6.3 Astra 通过 HTTP 或 SSE 发往 Responses 接口的失败尝试。旧日志不会补录。

- `enabled` 表示这次请求实际使用的账号是否开启兼容。若为 `false`，先核对事件中的账号 ID。
- `effort` 是出站推理强度。`converted: true` 表示兼容开关执行过改写。如果客户端本来就传了 `persistent`，也可能看到 `effort: persistent` 和 `converted: false`。
- `history_disabled: true` 表示历史配置中仍有已被后续配置覆盖的 `disabled`。判断本次请求应优先看 `effort`。若已发出 `persistent` 仍收到 `invalid_prompt`，请用该次的 `upstream_request_id` 向上游确认具体拒绝原因。
- 有 `group_ceiling` 时，请核对「分组管理 → 推理强度上限」。分组降档或拒绝策略优先，`max` 也属于限制。

诊断信息不包含提示词、请求正文或密钥。此版本不会自动重放已经输出内容的请求。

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

This modified distribution is based on [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api). Changes dated 2026-12-16 add an opt-in per-account GPT-6.3 Astra compatibility switch, direct Linux amd64 updates to this repository and require runtime credentials for Gemini CLI and Antigravity OAuth. Revision 2 adds bulk editing, scheduler snapshot support and diagnostics for failed Responses requests. Revision 3 redesigns the default home page and the sign-in pages. Original notices and licensing are retained. See [maintenance rules](AGENTS.md) before syncing a new upstream release.
