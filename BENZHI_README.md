这是一个使用 Go 开发的语义化版本依赖解析后端 API 服务。

# 语义化版本依赖解析服务

本项目是一个纯 Go 后端 API 服务，面向软件研发团队与 CI/CD 流水线，集中管理组件包版本发布与依赖声明，核心能力包括：依赖解析（择优选择满足约束的最高稳定版）、语义化版本比较、撤回（yank）、历史查询、锁文件生成、解析报告、批量解析、检索与分页，以及完整审计日志。数据默认使用 SQLite（文件 + WAL 模式，通过 `Store` 接口抽象）。

## 依赖

- Go 1.22+
- 无前端工程（纯 Go 后端）

## 标准构建 / 运行 / 测试命令

```sh
go build ./...              # 编译全部包
go test ./...               # 运行全部单元/HTTP 测试
go run ./cmd/server         # 启动服务（默认监听 :8080）
```

启动服务需要环境变量（均为可选，含默认值）：

| 环境变量 | 默认值 | 说明 |
| -------- | ------ | ---- |
| `PORT` | `8080` | 服务端口 |
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `DB_PATH` | `data/resolver.db` | SQLite 数据库文件路径 |

## 启动与冒烟验证

```sh
# 编译
go build ./...

# 运行测试
go test -count=1 ./...

# 启动服务
DB_PATH=data/resolver.db go run ./cmd/server

# 冒烟测试（另开终端，需 curl）
./scripts/smoke_test.sh
```

冒烟脚本会真实启动服务、请求 `/healthz`、发布包 `a`（依赖 `b ^1.0.0`）与 `b 1.2.0`、解析 `a`、生成锁文件与报告、批量解析、检索，随后撤回 `b 1.2.0` 并验证解析返回 409，最后用 trap 清理进程与临时数据。

## 镜像构建

使用保留完整 Go 工具链的 `benzhi.Dockerfile` 与构建脚本：

```sh
chmod +x build_benzhi_docker.sh

# 默认 linux/amd64
./build_benzhi_docker.sh semver-resolver

# 指定平台（linux/arm64 或 linux/amd64）
./build_benzhi_docker.sh semver-resolver linux/arm64
./build_benzhi_docker.sh semver-resolver linux/amd64

# 进入容器（进入 bash，保留完整 Go 工具链）
docker run -it semver-resolver:latest
```

镜像基于官方 `golang:1.22` 基础镜像，保留完整 Go 工具链，构建时预下载依赖并执行 `go build ./...`，启动后进入 bash，容器内离线即可编译与测试。
