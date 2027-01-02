# SeerCat 维护规则

## 上游与历史

- 本仓库只在用户要求同步时跟进 [Wei-Shaw/sub2api 的正式 Release](https://github.com/Wei-Shaw/sub2api/releases/latest)。核实 release 对应标签、提交和 VERSION，跳过草稿、预发布、main 未发布提交和独立 PR。未发布新版本时不要同步开发分支。
- 自维护仓库为 `gokele/sub2api`，公开历史从本仓库的初始快照开始。只提交自有变更和上游正式版之间的文件差异。禁止把上游 commit 作为父提交合并进自有分支，禁止推送上游标签、镜像推送、强制推送或自动向上游提 PR。保留原项目许可证和署名。
- 上游基线记录在 [FORK-NOTICE.md](FORK-NOTICE.md)。版本格式为 `上游三段版本-seerCat.修订号`。新上游版本从 1 开始，同一基线的额外发版递增修订号。VERSION 不带 v，Release 标签带 v。
- 默认使用简体中文撰写 GitHub 首页、提交说明、发布标题和正文。保留英文、日文文档入口和原作者署名。同步时单独复核自有 README、部署指南、开发指南和中文发布说明，避免用上游的广告、镜像或发布链接覆盖本版入口。

## 二开登记

新增改动使用 `SEERCAT-CUSTOM(功能标识)` 注释并登记修改日期、用途、入口、验证方法。版本文件等不可加注释的纯数据文件记在这里。

| 标识 | 需要复核的内容 |
| --- | --- |
| `model-quality` | 2026-12-31，管理员鹈鹕检测、后台任务与定时计划、账号评级、按天与按小时查看、授权用户展示和 7 天自动清理。入口与复核步骤见下方同日 .4、.3 和 .2 记录。 |
| `oauth-env` | 检查 Gemini CLI、Antigravity 的授权与刷新流程、部署示例与后台提示。只从运行环境读取对应的 OAuth 客户端凭据。检查同步差异、测试和最终二进制中没有内置凭据。 |
| `gpt63-persistent` | OpenAI 账号的 `extra.openai_gpt63_persistent_compat`，默认关闭。核对新增、编辑、批量编辑（勾选、筛选全量、默认保持、混选拒绝）、调度快照、中英文文案、HTTP、SSE、Chat、WebSocket 首帧和后续帧、透传与 HTTP 桥接。按实际出站模型判断，保留分组上限和拒绝策略。失败事件的 `gpt63_persistent` 只能携带固定枚举和布尔值，禁止增加原始请求字段。 |
| `ui-theme` | 2026-12-20，首页和登录类页面的“轨道中继站”外观，后台不受影响。入口为 `components/station/`、`components/layout/AuthLayout.vue`、`styles/station.css`、`assets/station/`、`i18n/locales/{zh,en}/station.ts`；`HomeView.vue` 的默认首页、`RegisterView.vue` 的票根与分栏、登录页的第三方按钮分组、找回和重设密码页的 `scene`。同步后核对自定义首页、精简首页、站点名和图标、注册开关、验证码、用户协议、第三方登录、模型价格开关仍有效；首页与登录类页面之间的过渡（`router/stationTransition.ts`，在 `main.ts` 安装，只作用于这几个路径）不影响其他路由和登录跳转；系统开启“减少动态效果”时全部动画关闭；新手教程（`StationGuide.vue`）的 Claude Code、Codex 配置与后台“使用密钥”弹窗一致，隐藏 CCS 导入按钮时不显示 CC Switch；常见问题（`StationFaq.vue`）的报错与网关返回一致；核对首页和页尾中继站、接入插画、远景、FAQ 天线和中英文文案。检查 `StationDial.vue` 星盘跟随与点按收讯、邮箱聚焦、密码光圈闭合、明文半开、发送邮件时的信封；检查手机宽度和深色模式。运行 `HomeView.compact`、`AuthLayout`、`RegisterView`、`station-transition` 测试。 |
| `config-path` | 2026-12-21，`backend/cmd/server/{main,config_path}.go` 在 CLI、安装检查、主进程启动前查找启动路径旁已有的 `config.yaml`。`backend/internal/setup/setup.go` 识别数据目录外已存在的显式配置文件。显式 `CONFIG_FILE` 或 `DATA_DIR` 优先，缺失时保留原有查找规则。用 `TestAdjacentConfig` 验证跨工作目录、显式覆盖、安装检测、重载端口、超时与错误路径。 |
| `fork-update` | `backend/cmd/server/VERSION`、更新服务、Redis 缓存隔离、版本徽章、安装脚本、本地打包和 `docs/releases/` 下的中文发布说明。核对版本比较、下载来源、归档校验、回滚和发布标记。 |

<!-- SEERCAT-CUSTOM(fork-update) SEERCAT-CUSTOM(gpt63-persistent) SEERCAT-CUSTOM(model-quality) -->
### 2027-01-02 · v0.2.35-seerCat.1 同步复核

- `gpt63-persistent` 复核 `openai_gateway_{forward,passthrough,request_body}.go` 中对 `prompt_cache_options` 的筛选和 SSE 空输出补全。运行 `TestOpenAIGatewayService_Forward_PromptCacheOptions`、`TestOpenAIStreamingPassthrough`、`TestGPT63PersistentCompactFallback` 和 `TestGPT63PersistentCompactAfterRejectedField`，检查压缩换模型后仍按实际出站模型重算持久推理，保留分组限制。
- `model-quality` 在 `account_handler.go`、`admin_{account,service}.go`、`wire.go` 和 `wire_gen.go` 复核账号筛选与后台任务。检查批量生图的定价依赖、账号分组平台校验与已有质量筛选和推理开关能同时生效。运行 `TestBatchRefreshTierCoversEveryPage`、`TestRedeemExportIncludesEveryPage`、`TestAdminService_.*GroupPlatformCompatibility`、`TestBatchImagePricing`、`TestModelQuality` 及前端 `Quality`、`BulkEditAccountModal` 和 `GroupSelector` 测试。
- 在隔离 PostgreSQL 运行 `TestChannelMonitorListAvailability24h` 与用户排序测试，前端核对 `ChannelStatusV1View.availability`。检查 `deploy/config.example.yaml` 更新 Gemini 缓存价格示例后仍保留 `oauth-env` 说明。复核登录、首页、SEO、`TestAdjacentConfig` 与嵌入式 Web。
- `fork-update` 以 [v0.2.35](FORK-NOTICE.md) 为基线，`backend/cmd/server/VERSION` 为 `0.2.35-seerCat.1`。核对[中文发布说明](docs/releases/v0.2.35-seerCat.1.md)、Linux amd64 单文件归档和独立校验文件，检查 `0.2.34-seerCat.4` 能检测到新版，本版不重复提示。

<!-- SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(fork-update) -->
### 2026-12-31 · v0.2.34-seerCat.4 按天查看与跳过空小时

- `model-quality` 复核 `backend/internal/handler/admin/model_quality_display.go`、`service/model_quality{,_display}.go` 和 `repository/model_quality_timeline.go`。按天时，列表和预览都发送 `period=day`，由通用 GET 拦截器传入浏览器时区。列表的 `before` 包含当天，预览的 `hour` 表示对应日期的本地起点。小时列表使用 `period=active_hour`，按原接口取单张预览。保留旧客户端的四小时窗口。运行 `TestModelQualityDisplayDay`、`TestModelQualityTimelineCalendarBounds` 和隔离 PostgreSQL 下的 `TestModelQualityTimeline` 系列，检查夏令时、样本排序、权限、过期与隐藏。
- 复核 `frontend/src/api/admin/modelQuality.ts`、`components/admin/quality/{QualityTimeline.vue,qualityLabels.ts}`。运行 `pnpm --dir frontend exec vitest run Quality`。检查管理员分组、账号与用户时间线默认近 7 个自然日、同日多张切换、按小时跨行对齐、只显示有作品的小时、移除最后一张后翻页、暗色手机横滑与隔离播放。确认浏览及切换不发起检测、不修改定时计划。
- `fork-update` 上游基线仍为 v0.2.34，`backend/cmd/server/VERSION` 设为 `0.2.34-seerCat.4`。核对[中文发布说明](docs/releases/v0.2.34-seerCat.4.md)、Linux amd64 单文件包及单独校验文件，验证 .3 能发现更新，.4 不重复提示。

<!-- SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(fork-update) -->
### 2026-12-31 · v0.2.34-seerCat.3 分组单次检测与实时进度

- `model-quality` 在 `backend/internal/service/model_quality_{jobs,schedule}.go` 按账号列表默认排序（名称、ID 升序）取首行，手动和定时检测每轮最多一个请求。复核 `QualityCheckForm.vue`、`QualityPlanSummary.vue`、`QualitySchedules.vue` 和 `ModelQualityView.vue`。检查首位变更需要确认、不可用跳过、旧计划强制一次、批量模式不变。
- `model-quality` 复核 `model_quality_{meter,probe,probe_response,worker}.go`、`model_quality.go`、`repository/model_quality_repo.go`、`257_seercat_quality_started_at.sql`。新迁移添加启动时间、预估输出数值和删除标记。检查只写进度数字，未完成的 HTML 不落库，估算不参与客户计费和实际用量汇总。运行 `TestModelQualityResponsesLiveProgress`、`TestModelQualityEstimateBoundaries`、`TestModelQualityGroupFirst`、`TestModelQualitySchedule`，在临时数据库验证 256 升 257、空库安装、刷新恢复、结束停表、异常与取消保留进度。同步上游时核对迁移编号及已发布文件校验值。
- 在 `api/admin/modelQuality.ts`、`useQualityRun.ts`、`QualityResultPanel.vue`、`qualityLabels.ts` 核对 SSE 进度、轮询回退、首次输出、输出估计与上游实报、总时限 300 秒和历史记录。运行 `pnpm --dir frontend run test:run Quality`，检查手机、暗色、中英文和刷新续计。
- `model-quality` 2026-12-31，按用户要求改为原始 HTML 自动播放。复核 `model_quality_player.{go,html}`、`server/routes/user.go`、`model_quality_display.go`、`QualityPreview.vue`、`QualityDisplaySettings.vue` 和 `modelQuality.ts`。移除旧前端 `qualityPreview.ts`。鉴权后 `format=html` 允许取原文，默认格式沿用 .2 的清洗规则。用户端仍限制可用分组，隐藏账号与任务信息。只有固定空播放器可匿名加载。运行 `TestModelQualityPlayerIsolation`、`TestModelQualityDisplayOriginalPlayback` 和 `QualityPreview.spec.ts`，检查双层隔离、脚本和动效、视口卸载、单次通道、站点 CSP、禁外连、重播及未授权访问。不得给隔离框加同源权限。
- `model-quality` 2026-12-31，复核 `model_quality_handler.go`、`model_quality_repo.go`、`account_repo_quality.go`、`admin.go`、`QualityGallery.vue` 和检测任务的删除交互。运行 `TestModelQualityDeleteArtwork`、`ModelQualityView.spec.ts`，核对二次确认、删除后刷新、清除源码和评级、账号历史回退、耗时与实际用量保留、仅移除时间线不删原作。
- `fork-update` 保持上游 v0.2.34，`backend/cmd/server/VERSION` 为 `0.2.34-seerCat.3`。核对[中文发布说明](docs/releases/v0.2.34-seerCat.3.md)、单文件归档与独立校验文件，验证 .2 发现更新、.3 不重复提示。

<!-- SEERCAT-CUSTOM(model-quality) SEERCAT-CUSTOM(fork-update) -->
### 2026-12-31 · v0.2.34-seerCat.2 模型质量检测

- `model-quality` 复核 `backend/internal/{service,repository,handler/admin}/model_quality*.go`、`account_repo_quality*.go`、`admin_account_quality*.go`、`server/routes/{admin,user}.go`、`wire.go` 及 Wire 自动生成的 `backend/cmd/server/wire_gen.go`。插件快照禁止携带评价。检查账号列表、导出、倍率刷新、批量操作和缓存标识使用一致筛选。迁移 `256_seercat_model_quality.sql` 新建独立表。上游若复用编号，先核对两个迁移的文件名、执行顺序和已部署库的校验记录，不修改已发布的 SQL。
- 后端执行 `go test -mod=readonly -tags=unit ./internal/service ./internal/handler/admin ./internal/repository -run '^Test(ModelQuality|AccountReadableSnapshot)'`。验证固定原文、同账号串行、代理与模型映射、终止流、凭据隔离和取消。用独立 PostgreSQL、Redis 从迁移 255 升级和空库安装，运行 `TestModelQuality` 集成用例。复核多进程领任务、定时触发的事务与版本冲突、关闭页面后后台执行、七天过期、分组授权和按完成时间归档。仅用模拟上游，禁止生产检测。
- 前端入口为 `ModelQualityView.vue`、`ModelQualityTimelineView.vue`、`components/admin/quality/`、`api/admin/modelQuality.ts`、`useModelQualityTimelineAccess.ts`、导航、账号管理和分组管理。运行 `pnpm --dir frontend run test:run Quality` 和全量回归。验证手机、暗色、中英文、断流回退、刷新恢复、四种定时方式、同小时切换、展示行增删改和下架。关闭后普通和精简模式均隐藏菜单，核对已打开页面的焦点与定时复查。用户端默认关闭，仅展示有权限的可见分组，旧版 SVG 格式不执行脚本、不发外部请求，不返回账号、原始 HTML 或任务字段。新版原始 HTML 播放器见同日 .3 记录。
- `fork-update` 维持上游 v0.2.34，`backend/cmd/server/VERSION` 为 `0.2.34-seerCat.2`。复核[中文发布说明](docs/releases/v0.2.34-seerCat.2.md)、Linux amd64 单文件归档、独立校验文件、上一修订号的升级提示和本版去重。

### 2026-12-31 · v0.2.34-seerCat.1 同步复核

- `gpt63-persistent` 核对 `openai_ws_forwarder_ingress.go`、`openai_ws_v2_passthrough_adapter.go` 的首轮连接失败切号和后续帧转换。运行 `TestHandleOpenAIWSIngressDialFailure_CrossAccountFailoverMatrix`、`TestProxyResponsesWebSocketV2Passthrough_DialFailureTriggersFailover`、`TestGPT63PersistentCompactFallback` 和 `TestRecordOpenAISafetyEvent_InvalidPromptNeverBansAtThresholdOneAndExcludesHistoricalRows`，检查分组限制、脱敏诊断与计数。复核中英文 `admin/accounts.ts` 的模型测试与兼容开关文案。
- `ui-theme`、`seo`、`config-path`、`oauth-env` 检查首页和认证页、嵌入式 Web、同目录配置与 OAuth 凭据。核对渠道禁用模型返回 404 的变更。用临时数据库运行迁移 255 和 `TestOpsAlertSilences`，验证告警静默生效。
- `fork-update` 将 `backend/cmd/server/VERSION` 设为 `0.2.34-seerCat.1`。三份 README 的冲突处理见[修改记录](FORK-NOTICE.md)，复核[中文发布说明](docs/releases/v0.2.34-seerCat.1.md)。检查单文件安装包与独立校验文件，验证 `0.2.33-seerCat.1` 能检测到本版，本版不重复提示。

### 2026-12-27 · v0.2.33-seerCat.1 同步复核

- `gpt63-persistent` 在 `openai_gateway_{forward,passthrough,request_body}.go`、`gateway_forward_as_responses.go`、`openai_reasoning_effort_policy.go` 合并用量档位与出站转换。按真实模型识别 Astra 的 `disabled` 和转换后的 `persistent`，分组策略沿用上游输入规则。运行 `TestGPT63PersistentForwardedUsage`、`TestGPT63PersistentCompactFallback`、`TestGPT63PersistentCompactAfterRejectedField`、`TestWSPassthroughUsageMeta_GPT63PersistentAndDowngradedAlias` 和 `TestResponsesRequestFiltered`。检查开关关闭、降档、拒绝、别名、活跃历史、首字等待、切换模型和跨主机重试预算。
- `oauth-env`、`config-path`、`ui-theme`、`seo` 复核 Antigravity UA 和 gzip、OAuth 环境变量、同目录启动、站点主题和登录页。用 `TestAuthHandlerForgotPassword_MultiDomainAllowlistResolution`、`TestSettingService_SEOFrontendURL` 与嵌入式 Web 测试确认密码重置白名单不改变首页规范地址。检查迁移 254 允许写入 8K 用量并保留视频豁免。
- `fork-update` 设置 `backend/cmd/server/VERSION` 为 `0.2.33-seerCat.1`。七个冲突文件的处理见[修改记录](FORK-NOTICE.md)。复核[中文发布说明](docs/releases/v0.2.33-seerCat.1.md)、文档入口和单文件安装包。确认 `0.2.32-seerCat.2` 发现更新，本版不重复提示。

### 2026-12-22 · v0.2.32-seerCat.2 压缩重试

- `gpt63-persistent` 在 `openai_gateway_forward.go`、`openai_gateway_passthrough.go` 和 `openai_gpt63_persistent_compat.go` 中按压缩请求每次实际出站的模型执行兼容与分组策略。换模型时用已清理的请求重新计算，保持历史配置不变。同步时复核 `openai_compact_fallback.go` 的重试条件、次数和输出前限制。运行 `TestGPT63PersistentCompactFallback` 与 `TestGPT63PersistentCompactAfterRejectedField`，检查双向切换、降档和拒绝、用量记录、失败诊断、连续重试及流式响应的模型记录。
- `fork-update` 沿用上游 `v0.2.32`，将 `backend/cmd/server/VERSION` 设为 `0.2.32-seerCat.2`。核对[中文发布说明](docs/releases/v0.2.32-seerCat.2.md)、Linux amd64 单文件包和独立校验文件，检查上一版 `.1` 能检测到更新，当前版 `.2` 不重复提示。

### 2026-12-22 · v0.2.32-seerCat.1 同步复核

- `gpt63-persistent` 复核 `openai_gateway_{forward,passthrough,request_body}.go` 的占位工具清理、重试和上游模型记录。运行 `openai_gpt63_persistent_diagnostics_test.go` 的 `TestGPT63PersistentPassthroughMaxToolCallsRetry`。在模拟上游明确拒绝 `max_tool_calls` 后检查两次出站均保持 `persistent`、真实工具与 `tool_choice` 不变，只有最终失败留下脱敏诊断。
- `fork-update` 将 `backend/cmd/server/VERSION` 设为 `0.2.32-seerCat.1`。复核[中文发布说明](docs/releases/v0.2.32-seerCat.1.md)中的模型兜底价和 MiniMax 白名单，核对 `TestClaude56PricingIsolatedFromOlderCatalogEntries`、`TestUsageLogLookaheadReportsMinimumOnlyWhenMoreRowsExist` 与前端 `Pagination.lowerBound`、`auth`。检查 `0.2.31-seerCat.1` 能发现本版，本版没有重复更新提示。
- `ui-theme`、`seo`、`config-path`、`oauth-env` 对照 `UseKeyModal.vue` 与 `StationGuide.vue`，确认新增 OpenCode 预设不影响 Claude Code、Codex 配置。构建后运行嵌入式网页测试、`TestAdjacentConfig` 与自有发布检查，扫描最终程序中的默认图标、主题素材、分享图和 Google OAuth 凭据。

### 2026-12-21 · v0.2.31-seerCat.1 同步复核

- `config-path` 在安装目录和工作目录放置不同的配置，分别用主进程、单进程和显式路径启动。核对安装向导、监听端口和热重载，已指定配置的实例继续使用原设置。
- `fork-update` 核对 `backend/cmd/server/VERSION`、[中文发布说明](docs/releases/v0.2.31-seerCat.1.md)、`deploy/install.sh` 的下载、备份和主进程检测。运行 `TestUpdateServicePerformUpdate`、`TestGracefulSupervisor` 与 `VersionBadge.restart`。失败保护测试需等每次探测日志出现后再切换测试配置。核对上一版 `0.2.30-seerCat.3` 能发现新版本且本版无重复提示。
- `gpt63-persistent` 在 `openai_gpt63_persistent_compat_test.go` 运行 `TestGPT63PersistentAPIKeyVideoReadPayload`，在 `BulkEditAccountModal.spec.ts` 确认混选 OAuth 和 API Key 时视频选项与推理开关互不覆盖。复核调度缓存与 `TestAccountRepoSuite/TestBulkUpdate_GPT63AndVideoOverrides`。在临时数据库验证迁移 253 保留原有 4K 价格、8K 缺省值、更新和清空。
- `seo` 与 `ui-theme` 在构建后运行 `go test -tags='embed unit' ./internal/web`。核对 `embed_on.go` 与 `seo_test.go` 中首页元数据、robots 与 sitemap 仍优先处理，丢失的静态资源返回 404 和 no-store。检查前端路由切换与热升级刷新。运行 `bash tools/check-seercat.sh` 检查 OAuth 凭据及更新源。

### 2026-12-20 · v0.2.30-seerCat.3 登录双栏与站点 SEO

- `ui-theme` 在 `AuthLayout.vue` 增加 `split`，只在登录、注册、找回和重置密码时开启。新增 `assets/station/auth-split.webp`，共 13 张 WebP。复核 `StationTicket.vue`、`styles/station.css` 和星盘位置。用 1920×814、1366×768、1280×720、390×844 检查验证码、提交按钮、票根、第三方登录、协议和暗色主题。运行 `AuthLayout`、`RegisterView`、`HomeView.compact`、`station-transition` 测试。
- `seo` 在 `backend/internal/service/setting_{parse,public}.go`、`frontend/src/stores/app.ts` 等处使用 SeerCat 作为空站名的默认值，保留已有配置。`settings_view.go` 与 `setting_public.go` 将前端地址和站点设置一起读取，原始地址不进入公开 JSON。运行 `TestSettingService_SEOFrontendURL` 复核读取失败、配置回退与字段隔离。检查 `frontend/index.html`、`vite.config.ts`、`src/{main.ts,App.vue,router/title.ts,utils/siteSeo.ts}`、中英文 `station.ts`、`public/{logo.svg,seer-preview.jpg}`。构建后核对 `backend/internal/web/{embed_on,html_cache,seo}.go` 注入的内容。只有公开的 `/` 与 `/home` 分享首页元数据，规范地址使用已配置前端地址下的 `/home`，SeerCat 留空时使用 `https://www.seercat.com/home`。确认后台模式、登录与回调页为 noindex，API 不变。运行前端 `siteSeo`、`title` 测试和 `(cd backend && go test -tags='embed unit' ./internal/web)` 检查缓存隔离、CSP、robots.txt、sitemap.xml 和分享图。
- `fork-update` 沿用上游 `v0.2.30`，将 `backend/cmd/server/VERSION` 设为 `0.2.30-seerCat.3`。核对[中文发布说明](docs/releases/v0.2.30-seerCat.3.md)，确认上一版 `.2` 能识别更新、当前版 `.3` 不重复提示，单文件包包含新版登录全景、默认图标及分享图。

### 2026-12-20 · v0.2.30-seerCat.2 主题更新

- `ui-theme` 在 `frontend/src/assets/station/` 保留 12 张新版 WebP。打包前核对桌面与手机首页、登录光圈、接入流程和 FAQ 三个收讯状态，确认旧图层不再进入构建产物。
- `fork-update` 将 `backend/cmd/server/VERSION` 设为 `0.2.30-seerCat.2`，沿用上游 `v0.2.30`。核对[中文发布说明](docs/releases/v0.2.30-seerCat.2.md)，并分别用 `.1` 和 `.2` 验证更新提示。

### 2026-12-17 · v0.2.30-seerCat.1 同步复核

- `gpt63-persistent` 在 `openai_gateway_request_body.go` 中单独识别出站用量，运行 `TestGPT63PersistentForwardedUsage` 验证当前轮不会被历史档位覆盖。核对 `scheduler_cache.go` 的两组开关，运行 `TestSchedulerCacheGPT63PersistentCompat`、`TestAccountRepoSuite/TestBulkUpdate_GPT63AndVideoOverrides` 和 `BulkEditAccountModal` 测试。
- `ui-theme` 在中英文 `station.ts` 中同步 CC Switch 客户端选择说明。对照 `KeysView` 的组合分组选项，运行 `HomeView.compact` 与 `KeysView` 测试。
- `fork-update` 将 `backend/cmd/server/VERSION` 设为 `0.2.30-seerCat.1`。复核自有文档入口和中文发布说明。确认上一版 `0.2.29-seerCat.3` 可识别更新，安装包只有一个可执行文件。

## 同步操作

<!-- SEERCAT-CUSTOM(fork-update) 2026-12-22 · 正式版全量同步与冲突确认，按下列步骤核对文件清单和合并结果。 -->

**完整同步上游正式版，有冲突由用户决定。** 以两次正式标签之间的全部文件差异为准，覆盖新增、修改、重命名和删除，包括代码、测试、配置、文档和资源。发布说明只用于辅助核对。保留兼容的二开，`VERSION` 按自维护版规则更新。任何需要取舍的改动都先向用户说明，不能自行跳过、覆盖或另写替代逻辑。

1. 确认工作区干净，为本次同步创建本地 `codex/` 分支。记录旧版本和上一份可用的安装包。在独立临时仓库读取上次和这次的官方发布标签，核对旧提交与二开登记一致。
2. 用 `git diff --name-status` 记录完整上游清单。对两个官方源码树生成 `git diff --binary --full-index`，补丁仅排除 `backend/cmd/server/VERSION`。先用 `git apply --check --index` 预检，结合 `git grep -n SEERCAT-CUSTOM` 检查同一功能的行为、默认值和兼容性。
3. 补丁无法直接应用、上游与二开行为冲突、上游已实现同类功能需要取舍，或需要舍弃任一方改动时，逐项列出文件、双方改动、可选处理方式和影响，交给用户决定。即使 Git 能自动三方合并，也要先报告预检失败项。可以在隔离目录试合并、核对其他文件。用户确认前不得将待决方案应用到自有分支，不得提交、推送或发布本次同步。
4. 无冲突的差异直接应用。冲突按用户选择处理，需要三方合并时仅把两棵树的对象取到本地临时引用，使用 `git apply --3way --index`。逐项对照上游清单与 `git diff --cached`，核验共改文件中双方的增删行。向用户说明未采用或调整的上游内容和原因。如有新的取舍，返回第 3 步。
5. 更新 VERSION 和 FORK-NOTICE.md 的基线、日期及变更记录，登记用户确认的冲突处理结果。确认没有私有配置、密钥、依赖目录、构建产物或测试日志进入暂存区。运行下面的检查后，以自有提交保存。推送前检查 `git rev-list --max-parents=0 HEAD` 只有一个自有根提交。

## 测试与发布

仓库已停用全部 GitHub Actions，不重新启用或触发工作流。测试、安全检查、构建和打包均在本地完成。使用仓库 go.mod 要求的 Go、Node 24 及 pnpm 9。用本地模拟上游验证，避开生产客户请求。

```bash
pnpm --dir frontend install --frozen-lockfile
make test-frontend
bash tools/check-seercat.sh
(cd backend && go test -mod=readonly -tags=unit ./...)
pnpm --dir frontend run build
git diff --check
```

经用户要求发布时，按[本地发版指南](DEV_GUIDE.md)执行。在已提交的干净源码上完成前端构建，运行 `bash tools/seercat-package.sh`，用 GitHub CLI 将本地制品上传到自有仓库。使用 `docs/releases/v<版本>.md` 的中文标题与正文，禁止自动生成英文发布说明。只改文档或发布文案时保持标签、版本号和安装包不变。

检查 `gokele/sub2api/releases/latest` 指向本次正式标签，确认 `sub2api_<版本>_linux_amd64.tar.gz` 和独立附件 `checksums.txt` 都可下载、校验通过。`tar -tzf` 的输出必须只有一行 `sub2api`，即根目录下已嵌入前端的可执行文件。许可证、源码与说明通过发布页链接提供。不要把带 `-seerCat.N` 的自有版本标成预发布。发布与生产安装分开进行。
