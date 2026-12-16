# scratch 运行层测试用例与报告

测试日期：2026-12-01（Asia/Shanghai）。本次范围是默认运行镜像从 GCR distroless 改为 `scratch`，以及新增 `--check-runtime` 自检入口。

**结论：8 项本机与静态检查通过；完整容器构建、容器运行和实际部署回归尚未验证。不能据此认定部署已经修复。** Go 测试中 47 个顶层用例通过、56 个跳过，跳过不计为通过。

## 执行环境与证据

- Linux 本机，普通用户 UID 1000；没有在 UID 65532 的最终容器中执行。
- 自检读取到宿主机 118 个可信 CA，两处时区可加载，临时文件可创建、写入和删除。这不证明镜像中的 CA 和 `/tmp` 正确，也不等于真实 HTTPS 请求成功。
- 此轮没有连接业务数据库或调用真实模型，没有重新执行浏览器 P0 验收。
- Docker socket 无访问权限，完整构建和容器自检受阻；本轮没有可用的独立 PostgreSQL/pgvector 测试库。
- [最初检查摘要](evidence/runtime-scratch-20261201.json)记录上一轮的结果；[本轮逐项结果](evidence/runtime-scratch-cases-20261201.json)记录 21:58 的复测与新增反例检查，包含 Go 用例名称及 pass/skip 状态。

上一轮已执行 Compose 解析、静态编译、ELF/时区检查、本机自检和 Go 测试。本轮将这些整理为可重复执行的脚本，并新增 RT-06、RT-07 两个失败场景；这两个场景不属于上一轮已完成的检查。

## 已执行用例

自动化入口：[scripts/test_runtime.py](../../scripts/test_runtime.py)。编译和 ELF 检查使用同一个临时二进制，结束后清理。

| 编号 | 步骤 / 输入 | 预期结果 | 实际结果 |
| --- | --- | --- | --- |
| RT-01 | 使用 `.env.example` 执行 `docker compose config --format json`，读取 partner 构建参数 | 默认 `RUNTIME_IMAGE` 为 `scratch` | 通过。仅解析配置，不调用 Docker daemon，也不能证明实际构建没有访问 GCR |
| RT-02 | `CGO_ENABLED=0`，按 Dockerfile 的 `-buildvcs=false -trimpath -ldflags="-s -w"` 编译 `./cmd/partner` | 编译退出码 0 | 通过 |
| RT-03 | 对 RT-02 二进制执行 `readelf -l -d` | 没有 `INTERP` 动态加载器和 `NEEDED` 共享库依赖 | 通过 |
| RT-04 | 检查二进制中的 `time/tzdata.loadFromEmbeddedTZData` | 包含内置时区加载代码 | 通过。属于静态证据，空运行层中的加载仍需 RT-10 验证 |
| RT-05 | 普通用户执行二进制的 `--check-runtime` | 用户可解析、可信 CA 非空、两处时区可加载、临时文件可写，返回 `status: ok` | 通过。宿主机 UID 1000、118 个 CA；不是容器结果 |
| RT-06 | 在新进程中把 `SSL_CERT_FILE`、`SSL_CERT_DIR` 指向不存在路径，再自检 | 非零退出，提示 `no trusted CA certificates` | 通过：成功拒绝缺少 CA 的环境 |
| RT-07 | 把 `TMPDIR` 指向不存在目录，再自检 | 非零退出，提示 `temporary directory is not writable` | 通过：成功拒绝不可用临时目录 |
| RT-08 | 清除 `PARTNER_TEST_DATABASE_URL` 后执行 `go test -json ./...` | 已执行测试无失败，并单独统计跳过项 | 退出码 0；47 个顶层用例通过、56 个跳过。没有完成真实 PostgreSQL/pgvector 集成验证 |

RT-06、RT-07 预期程序报错退出，因此实际非零退出是测试通过。自检代码见 [runtime_check.go](../../backend/cmd/partner/runtime_check.go)。

## 尚未完成的用例

| 编号 | 步骤 | 通过标准 | 当前状态 |
| --- | --- | --- | --- |
| RT-09 | 使用默认配置执行 `docker compose build partner` | 前端、移动 Web、Go、最终运行层全部构建成功；运行层无需拉取 GCR 镜像 | 受阻：Docker socket 权限不足 |
| RT-10 | 在 RT-09 的实际镜像中执行 `/app/partner --check-runtime` | 返回 `status: ok`、`uid: 65532`；CA、时区、临时文件检查全部通过 | 受阻：未完成镜像构建，无法启动容器 |
| RT-11 | 在隔离测试环境中，经应用的服务测试接口访问配置好的可信 HTTPS 测试服务 | DNS 可解析、TLS 校验成功、请求成功；不关闭证书校验 | 未执行。CA 数量检查不能替代此项 |
| RT-12 | 用独立 PostgreSQL/pgvector 和测试配置启动 Compose，检查健康状态、PC/移动 Web、配置保存与重启后持久化 | 应用健康、两端页面可访问；配置与测试数据重启后保留 | 未执行：缺少容器执行能力与独立测试库 |

## 重复执行

本机检查需要 Linux、Go 1.26、Python 3、Docker Compose 命令及 `readelf`（通常来自 binutils），以普通用户运行。首次下载 Go 依赖需要可用网络。无需访问 Docker daemon，不连接真实数据库，也不启动容器。

在项目根目录执行，Fish 同样支持：

**Bash / Zsh · Fish**

```sh
python3 scripts/test_runtime.py --report .data/runtime-check-report.json
```

脚本输出每项状态，以非零退出码表示有检查失败。Go 测试的跳过数记录在 JSON 中。脚本不代替容器验收。

具有 Docker 权限的环境可继续执行 RT-09、RT-10：

**Bash / Zsh**

```bash
sudo docker compose build partner &&
    sudo docker compose run --rm --no-deps partner /app/partner --check-runtime
```

**Fish**

```fish
sudo docker compose build partner
and sudo docker compose run --rm --no-deps partner /app/partner --check-runtime
```

这两条命令是待执行步骤，不是本报告已通过的证据。RT-11、RT-12 还需要独立测试配置、测试数据库与服务夹具；本报告没有完成这些准备。

## 与此前 P0 验收的关系

全系统网页验收另见 [P0 测试用例](p0-cases.md)和 [P0 测试报告](p0-report-20261201.md)。它们保留此前的功能测试结果，不属于这次运行层改动后的容器回归结果。
