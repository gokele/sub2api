<!-- SEERCAT-CUSTOM(fork-update) -->
# SeerCat · Sub2API

[简体中文](README.md) · English · [日本語](README_JA.md)

SeerCat is an independently maintained edition of [Sub2API](https://github.com/Wei-Shaw/sub2api). It provides an API gateway for scheduling upstream accounts, managing access and monitoring usage. [gokele](https://github.com/gokele/sub2api) publishes Linux amd64 binaries with the web interface embedded.

## Install and update

Download the Linux amd64 archive and `checksums.txt` from the [same release](https://github.com/gokele/sub2api/releases/latest). Run `sha256sum -c checksums.txt` before extracting the single executable, `sub2api`. The application needs PostgreSQL and Redis.

For an existing installation, back up the database, data directory, configuration and binary before replacing the executable. Keep the original keys and `DATA_DIR`. Gemini CLI and Antigravity OAuth require runtime credentials. See the [deployment guide](README_CN.md#google-oauth) for the variable names.

Once installed, use the version menu in the admin panel to check this repository for releases. Upgrading from v0.2.30 requires a regular restart. Starting with v0.2.31-seerCat.1, Linux uses a supervisor for rolling restarts. If neither `CONFIG_FILE` nor `DATA_DIR` is set, an existing `config.yaml` next to the executable takes precedence.

## GPT-6.3 Astra compatibility

For upstreams that require `persistent`, enable the compatibility setting on the relevant OpenAI API key or OAuth accounts. It rewrites matching `disabled` reasoning effort values and respects group limits. Bulk edits leave existing values unchanged by default. Failed HTTP and SSE Responses attempts can include a `gpt63_persistent` diagnostic in the upstream event.

[Changes](FORK-NOTICE.md) · [Local build](DEV_GUIDE.md) · [Upstream documentation](https://github.com/Wei-Shaw/sub2api/blob/v0.2.31/README.md)

Copyright (c) 2026 Wesley Liddick

[GNU LGPL v3.0 or later](LICENSE) · [GNU GPL v3](LICENSE-GPL-3.0)
