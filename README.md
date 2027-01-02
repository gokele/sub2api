<!-- SEERCAT-CUSTOM(fork-update) -->
<div align="center">

# SeerCat · Sub2API 自维护版

**面向自建 AI 网关的 Linux 单文件发行版**

[下载最新版本](https://github.com/gokele/sub2api/releases/latest) · [部署与迁移](README_CN.md) · [更新记录](https://github.com/gokele/sub2api/releases) · [源码构建](DEV_GUIDE.md)

简体中文 · [English](README_EN.md) · [日本語](README_JA.md)

</div>

SeerCat 由 [gokele](https://github.com/gokele) 基于 [Sub2API](https://github.com/Wei-Shaw/sub2api) 独立维护。它把多个上游账号接入同一套 API 网关，管理员可以按分组调度请求、管理密钥与配额，并在运维面板查看用量和失败原因。

本仓库跟进上游正式版本，单独发布 Linux amd64 安装包。管理界面已经编译进 `sub2api`，部署时无需单独安装前端。

[v0.2.35-seerCat.1 更新说明](docs/releases/v0.2.35-seerCat.1.md)涵盖渠道近 24 小时可用率、批量生图按张计价和账号分组校验。升级前请核对分组及模型权限。

## 宝塔启动与热升级

从 v0.2.31-seerCat.1 开始，未指定配置路径的实例会优先读取可执行文件旁的 `config.yaml`。从 v0.2.30 及更早版本首次升级需要普通重启。此后 Linux 默认支持热升级。详见[宝塔部署与升级](README_CN.md#后台在线更新)。

## 从这里开始

| 你的环境 | 下一步 |
| --- | --- |
| 第一次部署 | 准备 PostgreSQL 和 Redis，按[中文部署指南](README_CN.md)完成初始化。 |
| 正在运行上游版 | 先备份程序、配置和数据库。首次迁移手动替换可执行文件，保留原数据目录和密钥。 |
| 已安装 SeerCat | 点击管理后台的版本号，检查更新，确认安装并重启。更新和回滚都使用[本仓库的正式版本](https://github.com/gokele/sub2api/releases)。 |

> 下载时选择名称以 `_linux_amd64.tar.gz` 结尾的安装包和独立的 `checksums.txt`。GitHub 自动生成的 **Source code** 归档用于查看或编译源码。

## SeerCat 的改动

<!-- SEERCAT-CUSTOM(model-quality) -->
### 用同一条提示词对比模型表现

在管理后台打开 **模型质量检测**，选择账号或分组，输入模型 ID，核对预计请求数后提交。后台会让模型画一段鹈鹕骑自行车的动画。任务在关闭页面后继续执行，可以定时运行，也可并排对比两份作品并标记评级。

**指定分组只检测首个账号一次。** 账号按名称升序排列，同名时 ID 较小的在前。手动提交前会显示选中的账号，定时任务每次执行时重新选取。首个账号不可用就跳过。要对比多个账号，请使用「批量账号」。

检测卡片实时显示耗时和已接收的 Token。带「约」的数字根据已收到的文本估算，检测总用量仅统计上游报告的数值。单次检测总时限为 5 分钟，刷新页面和持续接收内容都不会重新计时。

每天检测一次时，在「定时任务」中将执行频率设为「每天」，选好时间并启用。时间线默认按天显示近 7 天的作品，同一天优先展示最新一张。切到「按小时」后，系统会跳过当前页没有作品的小时。[查看时间线与定时设置](docs/releases/v0.2.34-seerCat.4.md)

「展示管理」可以配置时间线上的每一行。用户端分组时间线默认关闭，只有你明确开启后，有权使用该分组的用户才能查看设为展示的作品。账号时间线仅管理员可见。

作品在隔离框里直接播放原始 HTML。能看到作品的用户也能取得作品源码。管理员可在检测卡片上点击「删除作品」，确认后清除源码和评级并从时间线移除，保留检测耗时和用量。只想停止展示时，选择时间线的「从时间线移除」。

检测消耗上游额度，不扣客户余额。动画和评价保留 7 天。一次结果受生成随机性影响，建议固定模型和推理强度后多次对比。详见[使用说明](docs/releases/v0.2.34-seerCat.2.md)。

### 按账号兼容 GPT-6.3 Astra

部分上游要求使用 `persistent` 表示持久推理。需要适配时，在「账号管理」编辑对应的 OpenAI API Key 或 OAuth 账号，打开「GPT-6.3 Astra 持久推理兼容」。

这个开关默认关闭。开启后，仅对匹配的 GPT-6.3 Astra 请求将推理强度从 `disabled` 转为 `persistent`。分组的推理强度上限和拒绝策略仍然优先。

<!-- SEERCAT-CUSTOM(gpt63-persistent) -->
从 [v0.2.32-seerCat.2](docs/releases/v0.2.32-seerCat.2.md) 开始，上下文压缩失败后如果切换模型重试，网关会按新模型重新判断是否转换。切回其他模型时不会沿用网关为 Astra 写入的 `persistent`。

| 操作范围 | 后台入口 |
| --- | --- |
| 只修改指定账号 | 勾选账号 → 批量编辑账号 → 选择「开启」或「关闭」 |
| 修改全部匹配账号 | 筛选 OpenAI → 批量更新 → 核对跨页总数后提交 |
| 保留每个账号原有的设置 | 选择「保持不变」 |

从 [v0.2.33-seerCat.1](docs/releases/v0.2.33-seerCat.1.md) 开始，用量记录会显示 GPT-6.3 的 Persistent 档位。即使账号兼容开关关闭，Astra 请求中的 `disabled` 也可以显示为 Persistent。确认是否改写了发给上游的参数，请查看失败请求的 `converted` 和 `effort` 字段。

### 查看失败请求的出站参数

在「运维监控 → 错误详情 → 诊断载荷 → 上游事件」查看 `gpt63_persistent`。其中 `enabled` 表示账号开关，`converted` 表示本次是否执行了改写，`effort` 表示出站推理强度。

从 [v0.2.34-seerCat.1](docs/releases/v0.2.34-seerCat.1.md) 起，普通 `invalid_prompt` 预检错误不计入自动封号。含明确安全策略提示的此类错误仅保留记录。

如果 `effort` 已是 `persistent`，仍收到 `invalid_prompt`，可把该次的 `upstream_request_id` 提供给上游核查。更多字段见[诊断说明](FORK-NOTICE.md#如何核对推理强度)。

### 独立发布与更新

版本号沿用上游的三段版本号，再追加 SeerCat 修订号。例如 [v0.2.35-seerCat.1](docs/releases/v0.2.35-seerCat.1.md) 表示基于上游 `v0.2.35` 的首个自维护版本。每次发布都在本地构建，提供单文件安装包和 SHA-256 校验文件。

> **Google OAuth 迁移提醒**
>
> 使用 Gemini Code Assist、Google One 或 Antigravity 的部署，请在升级前配置[对应的客户端凭据](README_CN.md#google-oauth)。只使用 OpenAI 的部署可跳过。

## 文档与维护

- [部署与迁移](README_CN.md) · 宝塔 Go 项目、初次安装、版本校验与回滚
- [各版本的修改说明](FORK-NOTICE.md) · 功能范围、默认值与兼容性
- [开发与本地发布](DEV_GUIDE.md) · 从源码编译、运行测试和发布中文版本说明
- [维护规则](AGENTS.md) · 同步上游正式版时如何保留自定义改动
- [支付配置](docs/PAYMENT_CN.md) · [插件开发](docs/PLUGIN_DEVELOPMENT.md) · [上游中文文档](https://github.com/Wei-Shaw/sub2api/blob/v0.2.35/README_CN.md)

## 来源与许可

本项目基于 [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) 修改，由 gokele 独立发布。请遵守所用上游服务的条款和适用法律。上游作者与本版的部署运营相互独立。

Copyright (c) 2026 Wesley Liddick

沿用 [GNU LGPL v3.0 或更高版本](LICENSE)。另附 [GNU GPL v3 全文](LICENSE-GPL-3.0) 和[修改记录](FORK-NOTICE.md)。
