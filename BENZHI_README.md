这是一个使用 Go 开发、以 SQLite 持久化数据的语义化版本依赖解析后端 API 服务。

# 语义化版本依赖解析服务

本项目面向软件研发团队、构建系统和 CI/CD 流水线，用于管理组件包的版本与依赖声明。服务遵循 SemVer 2.0 规则，可发布和撤回版本、比较版本号、查询版本历史，并为指定包解析完整依赖树。解析时优先选择满足约束的最高稳定版本；没有稳定版本可选时，才会选择预发布版本。

项目不包含前端页面，全部功能通过 JSON HTTP API 提供。数据默认保存在 SQLite 文件中，并启用 WAL 模式；发布、撤回及审计记录通过事务写入。

## 主要功能

- 发布组件版本及其依赖声明，并校验包名、版本号和版本约束。
- 撤回已发布版本；被撤回版本保留在历史记录中，但不再参与依赖解析。
- 解析多级依赖树，检测版本约束冲突和循环依赖。
- 按 SemVer 2.0 语义比较两个版本号。
- 查询指定包的版本历史。
- 生成固定依赖版本的可复现锁文件。
- 生成包含候选择中与跳过原因的解析报告。
- 批量解析多个根包，每个根包独立返回结果或错误。
- 分页检索包和版本，并可按版本状态过滤。
- 为发布和撤回操作保留审计日志。

## 环境要求

- Go 1.22 或更高版本
- 构建时可访问 Go 模块源，以下载 `modernc.org/sqlite` 等依赖
- 执行冒烟测试时需要 Bash 和 `curl`
- 使用容器方式时需要 Docker；多架构构建命令需要 Docker Buildx

## 构建

在项目根目录执行：

```sh
go mod download
go build ./...
```

也可以只构建服务可执行文件：

```sh
go build -o semver-resolver ./cmd/server
```

## 运行

直接运行服务：

```sh
go run ./cmd/server
```

或运行已经构建的可执行文件：

```sh
./semver-resolver
```

服务默认监听 `:8080`，SQLite 数据库默认写入 `data/resolver.db`。程序启动时会自动创建数据库目录、数据库表和索引。启动后可检查服务状态：

```sh
curl http://127.0.0.1:8080/healthz
```

正常响应为：

```json
{"status":"ok"}
```

### 配置

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | 当 `LISTEN_ADDR` 保持默认值时，用于设置监听端口 |
| `LISTEN_ADDR` | `:8080` | HTTP 服务监听地址，可设置为 `127.0.0.1:8080` 等值 |
| `DB_PATH` | `data/resolver.db` | SQLite 数据库文件路径 |

例如使用临时数据库并监听 9090 端口：

```sh
PORT=9090 DB_PATH=/tmp/semver-resolver.db go run ./cmd/server
```

如果需要明确指定监听主机和端口：

```sh
LISTEN_ADDR=127.0.0.1:9090 DB_PATH=/tmp/semver-resolver.db go run ./cmd/server
```

## 测试

运行全部单元测试、存储测试、服务测试和 HTTP 接口测试：

```sh
go test -count=1 ./...
```

运行端到端冒烟测试：

```sh
./scripts/smoke_test.sh
```

冒烟脚本会构建并启动真实服务，使用临时 SQLite 数据库检查健康接口，发布带依赖的包，验证依赖解析、锁文件、解析报告、批量解析和检索功能，然后撤回依赖版本并确认再次解析返回 HTTP 409。脚本退出时会清理临时进程和数据。

注意：冒烟脚本固定使用本机 `8080` 端口，运行前应确保该端口未被占用。

## API 概览

所有接口均使用 JSON。错误响应采用统一结构：

```json
{"error":{"code":"错误代码","message":"错误信息","details":{}}}
```

| 方法 | 路径 | 功能 |
| --- | --- | --- |
| `GET` | `/healthz` | 健康检查 |
| `POST` | `/v1/packages/{name}/versions` | 发布包版本 |
| `POST` | `/v1/packages/{name}/versions/{version}/yank` | 撤回包版本 |
| `GET` | `/v1/packages/{name}/versions` | 查询包的版本历史 |
| `POST` | `/v1/resolve` | 解析单个根包的依赖树 |
| `POST` | `/v1/lockfile` | 生成固定版本锁文件 |
| `POST` | `/v1/report` | 生成带候选说明的解析报告 |
| `POST` | `/v1/batch` | 批量解析多个根包 |
| `GET` | `/v1/compare?left=...&right=...` | 比较两个语义化版本 |
| `GET` | `/v1/search/packages?query=&page=&per_page=` | 分页检索包 |
| `GET` | `/v1/search/versions?package_name=&state=&page=&per_page=` | 分页检索版本 |

### 发布版本

先发布依赖包：

```sh
curl -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.2.0"}'
```

再发布依赖 `lib-b` 的应用包：

```sh
curl -X POST http://127.0.0.1:8080/v1/packages/app/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.0.0","dependencies":[{"package_name":"lib-b","constraint":"^1.0.0"}]}'
```

### 解析依赖

```sh
curl -X POST http://127.0.0.1:8080/v1/resolve \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"app","constraint":"^1.0.0"}'
```

### 比较版本

```sh
curl 'http://127.0.0.1:8080/v1/compare?left=1.0.0&right=1.0.1'
```

结果中的 `result` 为 `-1`、`0` 或 `1`，分别表示左侧版本小于、等于或大于右侧版本。

### 撤回版本

```sh
curl -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions/1.2.0/yank \
  -H 'Content-Type: application/json' \
  -d '{"actor":"ci"}'
```

## Docker

项目根目录的 `Dockerfile` 会构建精简的服务运行镜像：

```sh
docker build -t semver-resolver .
docker run --rm -p 8080:8080 -v semver-data:/app/data semver-resolver
```

构建指定平台的镜像：

```sh
docker buildx build --load --platform linux/amd64 -t semver-resolver:amd64 .
docker buildx build --load --platform linux/arm64 -t semver-resolver:arm64 .
```

仓库还提供保留完整 Go 工具链的开发镜像构建脚本，默认平台为 `linux/amd64`：

```sh
./build_benzhi_docker.sh semver-resolver-dev
./build_benzhi_docker.sh semver-resolver-dev linux/arm64
docker run --rm -it semver-resolver-dev:latest
```

## 项目结构

```text
cmd/server                 服务入口与依赖装配
internal/config            环境变量配置
internal/domain            包、版本、依赖和审计领域模型
internal/semver            版本解析、比较和约束匹配
internal/resolver          依赖图解析、候选择优与循环检测
internal/feature           锁文件、报告和批量解析结果模型
internal/service           业务编排与输入校验
internal/store             Store 接口、SQLite 实现、迁移与查询
internal/httpapi           HTTP 路由、处理器和 JSON 响应
scripts/smoke_test.sh      端到端冒烟测试
Dockerfile                 精简服务运行镜像
benzhi.Dockerfile          保留 Go 工具链的开发镜像
```
