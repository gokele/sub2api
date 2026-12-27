<!-- SEERCAT-CUSTOM(fork-update) -->
# SeerCat 开发与本地发布

[项目首页](README.md) · [维护规则](AGENTS.md) · [修改记录](FORK-NOTICE.md)

仓库为 [gokele/sub2api](https://github.com/gokele/sub2api)。GitHub Actions 已停用。测试和打包在本地完成，正式版由维护者使用 GitHub CLI 上传。推送提交不会创建 Release，也不会部署到服务器。

## 准备环境

- Go 版本以 [backend/go.mod](backend/go.mod) 为准。前端使用 Node.js 24 和 pnpm 9。
- 准备 Git、Bash、Make、tar 和 SHA-256 校验工具。正式发布还需要有仓库写入权限的 GitHub CLI。
- 首次获取源码可运行以下命令。已有本地仓库的维护者直接进入仓库根目录。

```bash
git clone https://github.com/gokele/sub2api.git
cd sub2api
pnpm --dir frontend install --frozen-lockfile
```

## 同步与版本号

只跟进 [Wei-Shaw/sub2api 正式版](https://github.com/Wei-Shaw/sub2api/releases/latest)。按照[维护规则](AGENTS.md)对比两次正式发布的文件差异，完整同步正式版差异，预检失败或遇到功能取舍时先请维护者确认。保留原项目署名和许可证，复核所有 `SEERCAT-CUSTOM` 标记。

每次发布前同步以下三处。

1. `backend/cmd/server/VERSION` 填写不带 `v` 的版本，例如 `0.2.33-seerCat.1`。相同基线递增修订号，新基线从 `.1` 开始。
2. `FORK-NOTICE.md` 记录上游正式标签、提交、修改日期、影响范围和验证方法。
3. 在 `docs/releases/` 新建与发布标签同名的 Markdown 文件，例如 [v0.2.33-seerCat.1.md](docs/releases/v0.2.33-seerCat.1.md)。首行以 `# ` 开头，包含中文标题和完整标签，第二行留空，之后是中文正文。说明用户能做什么、如何升级、哪些设置需要手动调整。附上本版源码、修改记录和许可证链接。

## 本地检查与构建

从仓库根目录执行。先安装锁定版本的依赖，再对本次修改进行检查。

```bash
pnpm --dir frontend install --frozen-lockfile
make test-frontend
bash tools/check-seercat.sh
(cd backend && go test -mod=readonly -tags=unit ./...)
git diff --check
```

涉及数据库、Redis 或迁移的改动，在隔离环境中补跑相关集成测试。不得使用生产凭据和客户请求。

使用中文提交说明保存已检查的改动。确认准备发布的提交已推送到自有仓库的 `main`，工作区干净，再构建嵌入前端的 Linux amd64 程序。

```bash
pnpm --dir frontend run build
bash tools/seercat-package.sh
```

输出目录为 `dist/v<版本>/`。压缩包内只有根目录下的 `sub2api`，`checksums.txt` 是独立附件。源代码和许可证通过发布页提供。

## 发布正式版

仅在确认要公开发布时执行。以下命令要求本地提交与远端 `main` 一致，已存在的标签不会重复发布。发布前请复核中文说明、版本号和本次打包结果。

```bash
(
  set -eu
  repo=gokele/sub2api
  version=$(tr -d '\r\n' < backend/cmd/server/VERSION)
  tag="v$version"
  notes="docs/releases/$tag.md"
  out="dist/$tag"
  archive="sub2api_${version}_linux_amd64.tar.gz"
  commit=$(git rev-parse HEAD)
  test -z "$(git status --porcelain)"
  test "$commit" = "$(gh api "repos/$repo/commits/main" --jq .sha)"
  tags=$(git ls-remote "https://github.com/$repo.git" "refs/tags/$tag")
  test -z "$tags"
  test -s "$notes"
  title=$(sed -n '1s/^# //p' "$notes")
  case "$title" in *"$tag"*) ;; *) exit 1 ;; esac
  test -n "$(sed -n '3,$p' "$notes")"
  (
    cd "$out"
    test "$(tar -tzf "$archive")" = sub2api
    if command -v sha256sum >/dev/null; then
      sha256sum -c checksums.txt
    else
      shasum -a 256 -c checksums.txt
    fi
  )
  sed -n '3,$p' "$notes" | gh release create "$tag" \
    "$out/$archive" "$out/checksums.txt" \
    --repo "$repo" --target "$commit" --title "$title" --notes-file - --latest
)
```

发布后核对[最新正式版本](https://github.com/gokele/sub2api/releases/latest)，重新下载两个附件并校验。用前一版的更新客户端确认能发现新版本，再检查当前版不会重复提示升级。生产安装另行安排。

仅调整文档或发布页文字时，保留已有标签、安装包和校验值。更新对应的中文版本说明文件后，只编辑 Release 标题和正文。

## 参考资料

[上游开发笔记](https://github.com/Wei-Shaw/sub2api/blob/v0.2.33/DEV_GUIDE.md)保留了 Windows 本地环境、Ent 代码生成和测试桩等常见问题。涉及仓库地址、分支同步或发布的操作，以本页和本仓库维护规则为准。
