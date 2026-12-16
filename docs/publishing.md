# 镜像与网站发布

栖伴的源码、应用镜像和介绍网站分别由 GitHub、GitHub Container Registry 和 GitHub Pages 托管。网站是独立的静态文档，真实管理后台仍在各自部署的 `/admin/`，网站没有模型密钥，也不连接个人服务器。

## 首次准备

1. 在仓库 Settings → Pages 选择 GitHub Actions 作为 Source。启用仓库的 Actions，确保可用 Pages 部署和包写入权限。参见 [GitHub Pages 自定义工作流](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)。
2. 提交前查看 `git status --short`，只加入源代码、公开示例与文档。不要提交真实 YAML、`.env`、设备签名、数据库、截图证据或个人测试数据。
3. 发布首个版本后，在个人或组织的 Packages → 对应镜像 → Package settings 中核对可见性。需要匿名拉取时将包设为 Public。镜像首次发布可能默认私有，仓库公开与包公开分别管理。参见 [GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)。

## 发布镜像

以健康接口中的版本号为准。修改版本或 Compose 服务时，运行以下命令同步安装文件。

```sh
python3 scripts/image_compose.py --version
python3 scripts/image_compose.py
python3 scripts/image_compose.py --check
bash scripts/build_site.sh
```

确认改动已提交并推送到 `main`，再给对应提交打标签。以下版本号仅作示例，已发布标签不要重复使用。

```sh
git tag v0.8.17
git push origin v0.8.17
```

工作流先校验标签与应用版本，在临时数据库上验证 Linux AMD64 版的健康接口、前后台和鉴权，成功后构建并推送 Linux AMD64 与 ARM64 镜像。使用 Actions 自带的 `GITHUB_TOKEN`。标签包括版本号和 `sha-` 加提交的前 12 位，安装文件固定到版本号。核对 [Actions](https://github.com/lemon956/ai-partner/actions) 后，可执行以下命令检查镜像。

```sh
docker buildx imagetools inspect ghcr.io/lemon956/ai-partner:0.8.17
docker pull ghcr.io/lemon956/ai-partner:0.8.17
```

默认安装文件只替换应用和网关的本地构建。数据库、网关、无头浏览器、Playwright 等第三方镜像沿用各自的上游来源。网关、浏览器等均为可选项。

## 维护介绍网站

日常更新直接编辑 `docs/` 下的 Markdown。新增页面时在 `website/main.go` 的 `pages` 中填入栏目、文件名（去掉扩展名）和导航标题。首页位于 `website/home.html`，公共模板位于 `website/layout.html`，样式和交互放在 `website/assets/`。操作截图使用独立测试环境和虚构数据，在截图上标出与步骤一致的编号。将确认可公开的 PNG 放入 `docs/images/setup/`，在 `website/main.go` 的 `screenshots` 列表中登记文件名（不含扩展名），然后在对应的文档中用 `![操作说明](images/setup/文件名.png)` 引用。构建测试会检查引用和文件格式，点击放大由网站统一提供。

后台操作步骤写在「管理后台」，只保留入口、字段和验证结果。调度规则、数据流与实现细节放入「工作原理」，在相关操作页末尾添加链接。

本地需要 Go 1.24 或更高版本、Python 3 和 Bash。在仓库根目录执行以下命令后访问 `http://127.0.0.1:4173/`。

```sh
bash scripts/build_site.sh
python3 -m http.server 4173 --bind 127.0.0.1 --directory website/dist
```

生成器会重建 `website/dist`、搜索索引和 `compose.yaml`。请勿手工编辑生成目录。推送文档或站点改动到 `main` 后，Actions 自动部署。拉取请求只执行构建验证。需要重新发布时可在 Partner documentation 工作流下选择 Run workflow 并指定 main。

## 自己维护分支

工作流按所在仓库的名称生成镜像地址。Fork 后如要默认使用自己的发行版，请同时更新 `scripts/image_compose.py` 和 `scripts/build_site.sh` 的默认仓库、README 和本页的示例链接，再重新生成安装文件。
