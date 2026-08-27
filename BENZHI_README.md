这是一个使用 Go 开发的语义化版本依赖解析后端 API 服务。

# 语义化版本依赖解析服务

本项目是一个纯 Go 后端 API 服务，面向软件研发团队与 CI/CD 流水线，集中管理组件包版本发布与依赖声明，核心能力包括：依赖解析（择优选择满足约束的最高稳定版）、语义化版本比较、撤回（yank）、历史查询、锁文件生成、解析报告、批量解析、检索与分页，以及完整审计日志。数据默认使用 SQLite（文件 + WAL 模式，通过 `Store` 接口抽象）。

## 环境要求

- Go 1.22+
- 冒烟测试需要 Bash 和 `curl`
- 容器构建需要 Docker；跨平台构建需要 Docker Buildx

## 标准构建 / 运行 / 测试命令

```sh
go build ./...              # 编译全部包
go test ./...               # 运行全部单元/HTTP 测试
go run ./cmd/server         # 启动服务（默认监听 :8080）
```

启动服务需要环境变量（均为可选，含默认值）：

| 环境变量 | 默认值 | 说明 |
| -------- | ------ | ---- |
| `PORT` | `8080` | `LISTEN_ADDR` 保持默认值时用于生成监听地址 |
| `LISTEN_ADDR` | `:8080` | HTTP 服务监听地址 |
| `DB_PATH` | `data/resolver.db` | SQLite 数据库文件路径 |

## 启动与冒烟验证

```sh
# 编译
go build ./...

# 运行测试
go test -count=1 ./...

# 启动服务
DB_PATH=data/resolver.db go run ./cmd/server

# 冒烟测试（另开终端，需 Bash 和 curl）
bash ./scripts/smoke_test.sh
```

冒烟脚本会真实启动服务、请求 `/healthz`、发布包 `a`（依赖 `b ^1.0.0`）与 `b 1.2.0`、解析 `a`、生成锁文件与报告、批量解析、检索，随后撤回 `b 1.2.0` 并验证解析返回 409，最后用 trap 清理进程与临时数据。

## API 概览

所有接口均返回 JSON；错误响应采用 `{"error":{"code":"...","message":"...","details":{...}}}` 结构。

| 方法 | 路径 | 功能 |
| ---- | ---- | ---- |
| `GET` | `/healthz` | 健康检查 |
| `POST` | `/v1/packages/{name}/versions` | 发布包版本及依赖声明 |
| `POST` | `/v1/packages/{name}/versions/{version}/yank` | 撤回指定版本 |
| `GET` | `/v1/packages/{name}/versions` | 查询版本历史 |
| `GET` | `/v1/compare?left=...&right=...` | 比较两个语义化版本 |
| `POST` | `/v1/resolve` | 解析依赖树 |
| `POST` | `/v1/lockfile` | 生成固定版本清单 |
| `POST` | `/v1/report` | 生成包含候选择取说明的解析报告 |
| `POST` | `/v1/batch` | 批量解析多个根包 |
| `GET` | `/v1/search/packages?query=&page=&per_page=` | 检索包并分页 |
| `GET` | `/v1/search/versions?package_name=&state=&page=&per_page=` | 按包名和状态检索版本并分页 |

发布依赖包和应用版本后解析依赖树：

```sh
curl -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.2.0"}'

curl -X POST http://127.0.0.1:8080/v1/packages/app/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"2.0.0","dependencies":[{"package_name":"lib-b","constraint":"^1.0.0"}]}'

curl -X POST http://127.0.0.1:8080/v1/resolve \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"app","constraint":"^2.0.0"}'
```

## 镜像构建

使用项目的多阶段 `Dockerfile` 构建并运行精简服务镜像：

```sh
docker build -t semver-resolver .
docker run --rm -p 8080:8080 -v semver-data:/app/data semver-resolver
```

如需保留完整 Go 工具链，可使用 `benzhi.Dockerfile` 对应的构建脚本：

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

开发镜像基于官方 `golang:1.22` 基础镜像，保留完整 Go 工具链，构建时预下载依赖并执行 `go build ./...`，启动后进入 Bash，可在容器中继续编译和测试。

## 项目结构

```text
cmd/server/          服务入口与依赖装配
internal/config/     环境变量配置
internal/domain/     包、版本、依赖与审计领域模型
internal/semver/     SemVer 解析、比较和约束匹配
internal/resolver/   候选选择、依赖图解析与循环检测
internal/feature/    锁文件、报告与批量结果模型
internal/service/    业务编排与输入校验
internal/store/      SQLite 持久化、迁移、查询与审计
internal/httpapi/    HTTP 路由、处理器与错误映射
scripts/             端到端冒烟测试脚本
```
