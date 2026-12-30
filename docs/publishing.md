# 镜像、APK 与网站发布

栖伴的源码、应用镜像和介绍网站分别由 GitHub、GitHub Container Registry 和 GitHub Pages 托管。网站是独立的静态文档，真实管理后台仍在各自部署的 `/admin/`，网站没有模型密钥，也不连接个人服务器。

发布时保留仓库根目录的 [MIT 许可证](https://github.com/lemon956/ai-partner/blob/main/LICENSE)。当前构建脚本将它放在应用镜像的 `/app/LICENSE` 以及 APK、HAP 输出目录中。Android 发布工作流会把它作为独立附件上传。第三方组件与模型保留各自的许可声明。

## 首次准备

1. 在仓库 Settings → Pages 选择 GitHub Actions 作为 Source。启用仓库的 Actions，确保可用 Pages 部署和包写入权限。参见 [GitHub Pages 自定义工作流](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)。

![GitHub 仓库顶部的 Settings 选项卡，从这里进入 Pages](images/setup/github-settings.png)

截图来源为[GitHub Docs · 配置 Pages 发布来源](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site)。

2. 提交前查看 `git status --short`，只加入源代码、公开示例与文档。不要提交真实 YAML、`.env`、签名私钥、口令、调试 Profile、数据库或含有个人数据的截图。
3. 发布首个版本后，在个人或组织的 Packages → 对应镜像 → Package settings 中核对可见性。需要匿名拉取时将包设为 Public。镜像首次发布可能默认私有，仓库公开与包公开分别管理。参见 [GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)。

![GitHub Packages 的包详情页，右下方打开 Package settings](images/setup/github-package.png)

截图来源为[GitHub Docs · 包的访问权限与可见性](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility)。

## 日常检查

向 `main` 推送代码或提交以 `main` 为目标的 PR 时，在 [Actions](https://github.com/lemon956/ai-partner/actions) 查看以下检查。日常检查不需要配置供应商密钥或移动端私钥。

| 工作流 | 检查内容 |
| --- | --- |
| [Partner CI](https://github.com/lemon956/ai-partner/actions/workflows/ci.yml) | Go 静态检查、编译、竞态检测、临时 PostgreSQL 与 pgvector 集成测试 |
| Partner CI | Web 客户端和管理后台分别安装锁定依赖、运行测试、检查类型并生成生产构建 |
| Partner CI | 鸿蒙客户端和设备交互测试、未签名 HAP 编译、包内权限和资源校验 |
| Partner CI | 脚本单元测试、两份 Compose 配置检查、AMD64 镜像启动和鉴权测试、ARM64 交叉构建 |
| [Android APK](https://github.com/lemon956/ai-partner/actions/workflows/android.yml) | 单元测试、Robolectric、Release 编译、lint、清单和离线形象资源检查 |
| [Partner documentation](https://github.com/lemon956/ai-partner/actions/workflows/pages.yml) | PR 及影响文档的主分支改动会检查命令示例并构建站点，只有主分支可以部署 |

鸿蒙工作流使用[华为云命令行工具](https://repo.huaweicloud.com/harmonyos/ohpm/5.1.0/)，解压前核对 SHA-256。HAP 只用于构建检查，安装到设备前请按[鸿蒙客户端指南](harmony-client.md)签名。手动运行 Partner CI 可重跑服务端、前端、鸿蒙、脚本和镜像检查，无需发布新版本。

## 发布 Android 安装包

用户从 [GitHub Releases](https://github.com/lemon956/ai-partner/releases) 下载 `partner-android.apk`。每次发布同时提供 SHA-256 文件和对应标签的源码。Android 标签以 `android-v` 开头，服务端镜像使用单独的 `v` 标签。

### 维护者签名

1. 在 `android/app/build.gradle.kts` 中更新 `versionName` 和递增的 `versionCode`。先核对已备份的正式签名文件。正式发布必须沿用原有密钥。Fork 请配置自己的包名和证书指纹，并同步修改 `scripts/android-release.py` 中的包名校验和 `CERT`。
2. 使用与工作流一致的 Linux 构建环境、JDK 17、Node.js 24、npm、Android SDK 35、Build Tools 35.0.0、Python 3.11+ 和标准 zlib。设置 `JAVA_HOME`、`ANDROID_HOME`。在干净的源码目录执行以下命令。

**Bash / Zsh · Fish**

```sh
python3 -m venv .build/release-tools
.build/release-tools/bin/pip install --only-binary=:all: --require-hashes -r scripts/android-release-requirements.txt
npm --prefix frontend ci
bash scripts/build-native-android.sh
.build/release-tools/bin/python scripts/android-release.py extract .build/android-native/partner-release.apk
```

3. 提取脚本核对 APK 的包名、版本、发布证书和签名，只生成 `android/signatures/<versionCode>/` 下的公开签名块、偏移和文件 SHA-256。已有版本目录不会被覆盖。将源码与这三个文件一同提交到 `main`。不要提交 `.signing/`、密钥库、口令或设备调试文件。

### 在 GitHub 上验证与发布

打开 [Android APK 工作流](https://github.com/lemon956/ai-partner/actions/workflows/android.yml)。每次运行都会编译 Release 包、执行 lint，并检查包名、版本和离线通话资源。

- **日常构建**　主分支推送和 PR 未变更签名目录时，只检查构建和测试结果，不生成下载包。
- **发布验证**　改动签名数据、手动运行工作流或推送 Android 版本标签时，Actions 还会按 [F-Droid 的可复现构建方法](https://f-droid.org/en/docs/Reproducible_Builds/)附上公开签名，核对整个 APK 的 SHA-256 和签名证书。手动运行时请选择对应的发布标签或与签名匹配的分支。签名数据缺失或不匹配会导致验证失败。PR 不上传签名包。

私钥只在维护者本地使用。只有推送 Android 版本标签并通过验证后，工作流才会创建 GitHub Release。

确认对应提交验证通过后，用下列命令发布。将示例版本替换为实际 `versionName`，确认当前提交与已验证版本一致。

**Bash / Zsh · Fish**

```sh
git tag android-v1.2.3
git push origin android-v1.2.3
```

标签触发重新构建与验签。校验失败时不会创建 Release，请比对源码、SDK、JDK 和 ZIP 压缩实现。成功后检查 APK 直链和校验文件，并同步更新下载入口。

## 发布镜像

以健康接口中的版本号为准。修改版本或 Compose 服务时，运行以下命令同步安装文件。

**Bash / Zsh · Fish**

```sh
python3 scripts/image_compose.py --version
python3 scripts/image_compose.py
python3 scripts/image_compose.py --check
bash scripts/build_site.sh
```

确认改动已提交并推送到 `main`，再给对应提交打标签。以下版本号仅作示例，已发布标签不要重复使用。

**Bash / Zsh · Fish**

```sh
git tag v0.8.18
git push origin v0.8.18
```

工作流先校验标签与应用版本，在临时数据库上验证 Linux AMD64 版的健康接口、前后台和鉴权，成功后构建并推送 Linux AMD64 与 ARM64 镜像。使用 Actions 自带的 `GITHUB_TOKEN`。标签包括版本号和 `sha-` 加提交的前 12 位，安装文件固定到版本号。核对 [Actions](https://github.com/lemon956/ai-partner/actions) 后，可执行以下命令检查镜像。

**Bash / Zsh · Fish**

```sh
docker buildx imagetools inspect ghcr.io/lemon956/ai-partner:0.8.18
docker pull ghcr.io/lemon956/ai-partner:0.8.18
```

默认安装文件只替换应用和网关的本地构建。数据库、网关、无头浏览器、Playwright 等第三方镜像沿用各自的上游来源。网关、浏览器等均为可选项。

## 维护介绍网站

日常更新直接编辑 `docs/` 下的 Markdown。新增页面时在 `website/main.go` 的 `pages` 中填入栏目、文件名（去掉扩展名）和导航标题。首页位于 `website/home.html`，公共模板位于 `website/layout.html`，样式和交互放在 `website/assets/`。操作截图使用独立测试环境和虚构数据，在截图上标出与步骤一致的编号。将确认可公开的 PNG 放入 `docs/images/setup/`，在 `website/main.go` 的 `screenshots` 列表中登记文件名（不含扩展名），然后在对应的文档中用 `![操作说明](images/setup/文件名.png)` 引用。构建测试会检查引用和文件格式，点击放大由网站统一提供。

「工作原理」每页先给出模块关系图。模块名和职责取自标题下方的 Markdown 引用列表，改名时同步更新 [architecture.json](../website/architecture.json)。模型绑定、搜索策略和追踪记录的操作步骤随管理指南维护。

| 图中元素 | 字段顺序 |
| --- | --- |
| `bands` 分组 | 名称、左边距百分比、宽度百分比、起始行、结束行、色调 |
| `nodes` 模块 | 名称、副标题、图标、中心横坐标百分比、行号、宽度百分比、可选样式 |
| `edges` 连线 | 起点、终点、接口说明、可选类型（`one` 单向、`both` 双向、`async` 异步）、可选走线（`side` 侧向、`rail` 绕行） |

终端命令上方标注适用的 Shell。三者通用时用 **Bash / Zsh · Fish** 和 `sh` 代码块。语法有差异时依次写 **Bash / Zsh** 和 **Fish**，分别使用 `bash` 和 `fish` 代码块，两段之间只保留 **Fish** 标签。行内命令应在三种终端下通用。配置文件仍使用 `dotenv`、`yaml` 等对应标记。

安装 Bash、Zsh 和 Fish 后，可在仓库根目录运行 `python3 scripts/check_doc_shells.py`，检查已纳入 Git 的 Markdown 文件。检查只解析命令语法，部署操作不会执行。

本地需要 Go 1.24 或更高版本、Python 3 和 Bash。在仓库根目录执行以下命令后访问 `http://127.0.0.1:4173/`。

**Bash / Zsh · Fish**

```sh
bash scripts/build_site.sh
python3 -m http.server 4173 --bind 127.0.0.1 --directory website/dist
```

生成器会重建 `website/dist`、搜索索引和 `compose.yaml`。请勿手工编辑生成目录。推送文档或站点改动到 `main` 后，Actions 自动部署。拉取请求只执行构建验证。需要重新发布时可在 Partner documentation 工作流下选择 Run workflow 并指定 main。

![GitHub Actions 的 Run workflow 按钮，栖伴仓库中先选 Partner documentation 工作流](images/setup/github-workflow.png)

截图来源为[GitHub Docs · 手动运行工作流](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow)。

## 自己维护分支

工作流按所在仓库的名称生成镜像地址。Fork 后如要默认使用自己的发行版，请同时更新 `scripts/image_compose.py` 和 `scripts/build_site.sh` 的默认仓库、README 和本页的示例链接，再重新生成安装文件。
