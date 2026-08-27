这是一个使用 Go 构建的语义化版本依赖解析后端 API 服务，为软件团队和 CI/CD 流水线提供包版本管理、依赖解析与版本检索能力。

# 语义化版本依赖解析服务

服务通过 JSON HTTP API 集中管理组件包版本及依赖声明，核心能力包括依赖解析（优先选择满足约束的最高稳定版）、语义化版本比较、版本撤回、历史查询、锁文件生成、解析报告、批量解析、检索与分页，以及发布和撤回操作的审计记录。数据默认使用 SQLite 文件和 WAL 模式持久化，并通过 `Store` 接口隔离存储实现。

## 环境要求

- Go 1.22 或更高版本。
- 运行冒烟测试时需要 Bash 和 `curl`。
- 构建容器镜像时需要 Docker；跨平台构建需要 Docker Buildx。

项目没有前端工程，也不依赖外部数据库服务。Go 模块依赖会由 `go mod download`、`go build` 或 `go test` 自动下载。

## 构建、运行与测试

```sh
# 下载模块依赖
go mod download

# 构建可执行文件
mkdir -p bin
go build -o ./bin/semver-resolver ./cmd/server

# 运行全部单元测试、存储测试、服务测试和 HTTP 测试
go test -count=1 ./...

# 直接运行源码（默认监听 :8080）
go run ./cmd/server

# 或运行已构建的可执行文件
./bin/semver-resolver
```

如果只需要检查所有 Go 包能否成功编译，可执行：

```sh
go build ./...
```

启动服务需要环境变量（均为可选，含默认值）：

| 环境变量 | 默认值 | 说明 |
| -------- | ------ | ---- |
| `PORT` | `8080` | 使用默认监听地址时设置监听端口 |
| `LISTEN_ADDR` | `:8080` | 完整监听地址；非默认值优先于 `PORT` |
| `DB_PATH` | `data/resolver.db` | SQLite 数据库文件路径；可设为 `:memory:` 使用内存数据库 |

数据库目录不存在时会在启动阶段自动创建，数据库表结构也会自动迁移。以下命令使用 `9000` 端口和指定数据库文件启动服务：

```sh
PORT=9000 DB_PATH=/tmp/semver-resolver.db go run ./cmd/server
```

## 启动与冒烟验证

```sh
# 构建可执行文件
go build -o /tmp/semver-resolver ./cmd/server

# 运行测试
go test -count=1 ./...

# 启动服务；按 Ctrl+C 可停止
DB_PATH=data/resolver.db go run ./cmd/server

# 冒烟测试（另开终端，需 curl）
./scripts/smoke_test.sh
```

冒烟脚本会在临时目录中构建并启动真实服务，请求 `/healthz`，发布包 `a`（依赖 `b ^1.0.0`）与 `b 1.2.0`，解析 `a`，生成锁文件与报告，执行批量解析和检索，随后撤回 `b 1.2.0` 并验证解析返回 `409`，最后通过 `trap` 清理进程与临时数据。脚本固定使用本机 `8080` 端口，执行前需确保该端口未被占用。

## API 概览

所有响应均为 JSON。错误采用统一结构：

```json
{"error":{"code":"constraint_conflict","message":"constraint conflict","details":{}}}
```

| 方法 | 路径 | 功能 |
| ---- | ---- | ---- |
| `GET` | `/healthz` | 检查服务和 SQLite 是否可用 |
| `POST` | `/v1/packages/{name}/versions` | 发布包版本及依赖声明 |
| `POST` | `/v1/packages/{name}/versions/{version}/yank` | 撤回指定版本 |
| `GET` | `/v1/packages/{name}/versions` | 查询包的版本历史 |
| `GET` | `/v1/compare?left=...&right=...` | 比较两个 SemVer 版本 |
| `POST` | `/v1/resolve` | 解析单个根包的依赖树 |
| `POST` | `/v1/lockfile` | 生成去重并按包名排序的固定版本列表 |
| `POST` | `/v1/report` | 生成包含选择及跳过原因的解析报告 |
| `POST` | `/v1/batch` | 独立解析多个根包 |
| `GET` | `/v1/search/packages?query=&page=&per_page=` | 按名称检索包并分页 |
| `GET` | `/v1/search/versions?package_name=&version=&state=&page=&per_page=` | 按条件检索版本并分页 |

版本约束支持空约束、`*`、`x`、精确版本、`^`、`~`、`>`、`>=`、`<`、`<=`、通配版本、空格组合条件和由 `||` 分隔的条件组。检索默认页码为 `1`、每页 `20` 条，每页最多 `100` 条；版本状态只接受 `active` 或 `yanked`。

### 发布并解析依赖

```sh
# 发布依赖包
curl -fsS -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.2.0"}'

# 发布依赖 lib-b 的应用
curl -fsS -X POST http://127.0.0.1:8080/v1/packages/app/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"2.0.0","dependencies":[{"package_name":"lib-b","constraint":"^1.0.0"}]}'

# 解析完整依赖树
curl -fsS -X POST http://127.0.0.1:8080/v1/resolve \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"app","constraint":"^2.0.0"}'
```

将相同的解析请求体发送到 `/v1/lockfile` 可获得固定版本列表，发送到 `/v1/report` 可获得候选版本的选择与跳过原因。

### 比较、检索与撤回版本

```sh
curl -fsS 'http://127.0.0.1:8080/v1/compare?left=1.0.0&right=1.0.1'
curl -fsS 'http://127.0.0.1:8080/v1/search/packages?query=lib&page=1&per_page=20'
curl -fsS 'http://127.0.0.1:8080/v1/search/versions?package_name=lib-b&state=active&page=1&per_page=20'

curl -fsS -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions/1.2.0/yank \
  -H 'Content-Type: application/json' \
  -d '{"actor":"ci"}'

curl -fsS http://127.0.0.1:8080/v1/packages/lib-b/versions
```

撤回是逻辑状态变更：版本仍保留在历史记录中，但不再参与依赖解析。重复发布或重复撤回返回 `409`，自依赖声明返回 `422`，非法版本、约束或包名返回 `400`。

## Docker 镜像

根目录的 `Dockerfile` 使用 Go 1.22 Alpine 构建服务，并在 Alpine 3.20 运行时镜像中以非 root 用户启动：

```sh
docker build -t semver-resolver:latest .
docker run --rm -p 8080:8080 -v semver-data:/app/data semver-resolver:latest
```

构建指定平台的运行镜像：

```sh
docker buildx build --load --platform linux/amd64 -t semver-resolver:amd64 .
docker buildx build --load --platform linux/arm64 -t semver-resolver:arm64 .
```

仓库还提供基于 `benzhi.Dockerfile`、保留完整 Go 工具链的开发镜像构建脚本：


```sh
chmod +x build_benzhi_docker.sh

# 默认 linux/amd64
./build_benzhi_docker.sh semver-resolver-dev

# 指定平台（linux/arm64 或 linux/amd64）
./build_benzhi_docker.sh semver-resolver-dev linux/arm64
./build_benzhi_docker.sh semver-resolver-dev linux/amd64

# 进入带源码和 Go 工具链的容器
docker run --rm -it semver-resolver-dev:latest
```

## 项目结构

```text
cmd/server/          HTTP 服务入口与依赖装配
internal/config/     环境变量配置
internal/domain/     包、版本、依赖和审计领域模型
internal/semver/     SemVer 解析、比较与约束匹配
internal/resolver/   候选选择、依赖图构建和循环检测
internal/feature/    锁文件、报告与批量结果模型
internal/service/    输入校验与业务编排
internal/store/      Store 接口、SQLite 实现和迁移
internal/httpapi/    路由、处理器和 JSON 响应
scripts/             端到端冒烟测试脚本
```
