这是一个使用 Go 开发的语义化版本依赖解析后端 API 服务。

# SemVer Dependency Resolver

本项目面向软件研发团队、包发布系统和 CI/CD 流水线，用于管理组件包版本及其依赖声明。服务遵循 SemVer 2.0 解析和比较版本，能够从 SQLite 中的有效版本生成完整依赖树，并提供版本撤回、锁文件、解析报告、批量解析、分页检索和审计记录等能力。项目不包含前端页面，所有业务功能均通过 JSON HTTP API 暴露。

## 主要能力

- 发布符合 SemVer 2.0 的包版本及依赖约束。
- 撤回已发布版本；撤回版本保留在历史记录中，但不再参与解析。
- 递归解析依赖树并检测直接或间接循环依赖。
- 在满足约束的候选中优先选择最高稳定版；没有稳定版时使用最高预发布版。
- 比较两个语义化版本，返回小于、等于或大于结果。
- 生成按包名排序、去重并固定到具体版本的锁文件。
- 生成包含选中原因、跳过候选及多版本冲突信息的解析报告。
- 在一次请求中独立解析多个根包，并分别返回成功或失败结果。
- 按名称、版本和状态检索数据，支持分页。
- 使用 SQLite 文件持久化数据，启用外键；文件数据库使用 WAL 模式。
- 发布和撤回操作会在对应数据事务中写入审计日志。

## 技术要求

- Go 1.22 或更高版本。
- 运行冒烟测试时需要 Bash、`curl` 和空闲的本机 8080 端口。
- 使用容器构建时需要 Docker；多架构构建需要 Docker Buildx。

项目只有一个直接依赖：纯 Go SQLite 驱动 `modernc.org/sqlite`，因此本地构建不要求安装系统 SQLite 或启用 CGO。

## 获取依赖与构建

在项目根目录执行：

```sh
go mod download
go build ./...
```

若需要生成可直接运行的二进制文件，可执行：

```sh
mkdir -p bin
go build -o bin/semver-resolver ./cmd/server
```

## 运行服务

直接从源码启动：

```sh
go run ./cmd/server
```

默认监听 `:8080`，数据库文件为 `data/resolver.db`。数据库父目录、数据表和索引会在服务启动时自动创建。成功启动后可检查健康状态：

```sh
curl -i http://127.0.0.1:8080/healthz
```

正常响应为 HTTP 200 和：

```json
{"status":"ok"}
```

也可以使用临时数据库和自定义端口运行：

```sh
PORT=9090 DB_PATH=/tmp/semver-resolver.db go run ./cmd/server
```

### 环境变量

| 变量 | 默认值 | 作用 |
| --- | --- | --- |
| `PORT` | `8080` | 当监听地址仍为默认值时，用它生成 `:<PORT>`。 |
| `LISTEN_ADDR` | `:8080` | HTTP 服务监听地址，例如 `127.0.0.1:9090`。自定义该值时优先使用该地址。 |
| `DB_PATH` | `data/resolver.db` | SQLite 数据库文件；设为 `:memory:` 可使用内存数据库。 |

进程接收 `SIGINT` 或 `SIGTERM` 后停止监听并关闭数据库连接。

## 测试

运行全部单元测试、存储测试、服务测试和 HTTP 处理器测试：

```sh
go test -count=1 ./...
```

运行 Go 的竞态检测：

```sh
go test -race -count=1 ./...
```

运行端到端冒烟测试：

```sh
./scripts/smoke_test.sh
```

冒烟脚本会编译并启动真实服务，检查健康接口，发布 `a` 和 `b`，解析依赖树，验证锁文件、解析报告、批量解析及检索接口，再撤回 `b@1.2.0` 并确认后续解析返回 HTTP 409。脚本通过临时目录保存数据库和二进制，并在退出时清理服务进程及临时数据。执行前请确保 8080 端口未被占用。

## 快速使用示例

以下命令假定服务运行在 `http://127.0.0.1:8080`。

### 1. 发布依赖包

```sh
curl -i -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.2.0"}'
```

### 2. 发布带依赖的应用

```sh
curl -i -X POST http://127.0.0.1:8080/v1/packages/app/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"2.0.0","dependencies":[{"package_name":"lib-b","constraint":"^1.0.0"}]}'
```

发布成功返回 HTTP 201。包名最长 255 字节，只能包含小写字母、数字、`-`、`_` 和 `.`，且首尾不能是分隔符；版本不能依赖自身。

### 3. 解析依赖树

```sh
curl -sS -X POST http://127.0.0.1:8080/v1/resolve \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"app","constraint":"^2.0.0"}'
```

成功结果是由 `package_name`、`version`、`selected` 和可选 `children` 组成的递归树。

### 4. 比较版本

```sh
curl -sS 'http://127.0.0.1:8080/v1/compare?left=1.0.0&right=1.0.1'
```

响应为 `{"result":-1}`。结果 `-1`、`0`、`1` 分别表示左侧版本小于、等于、大于右侧版本；构建元数据不影响 SemVer 优先级。

### 5. 撤回版本

```sh
curl -i -X POST http://127.0.0.1:8080/v1/packages/lib-b/versions/1.2.0/yank \
  -H 'Content-Type: application/json' \
  -d '{"actor":"release-bot"}'
```

版本撤回后状态变为 `yanked`，不会再成为依赖解析候选。重复撤回返回 HTTP 409。

## API 一览

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/healthz` | 检查 HTTP 服务和数据库是否可用。 |
| `POST` | `/v1/packages/{name}/versions` | 发布版本；请求体包含 `version` 和可选 `dependencies`。 |
| `GET` | `/v1/packages/{name}/versions` | 按发布时间倒序列出指定包的全部版本，包含已撤回版本。 |
| `POST` | `/v1/packages/{name}/versions/{version}/yank` | 撤回版本；请求体可包含 `actor`。 |
| `GET` | `/v1/compare?left=...&right=...` | 比较两个 SemVer 版本。 |
| `POST` | `/v1/resolve` | 根据 `package_name` 和 `constraint` 解析依赖树。 |
| `POST` | `/v1/lockfile` | 解析依赖并返回 `generated_at` 与固定版本 `entries`。 |
| `POST` | `/v1/report` | 返回每个节点的选中版本、原因、跳过候选及冲突信息。 |
| `POST` | `/v1/batch` | 独立解析请求体 `roots` 中的多个根包。 |
| `GET` | `/v1/search/packages` | 按 `query` 子串检索包，支持 `page` 和 `per_page`。 |
| `GET` | `/v1/search/versions` | 按 `package_name`、`version` 子串和 `state` 检索版本。 |

### 锁文件、报告和批量请求

锁文件与报告使用和 `/v1/resolve` 相同的请求体：

```json
{"package_name":"app","constraint":"^2.0.0"}
```

批量解析请求示例：

```sh
curl -sS -X POST http://127.0.0.1:8080/v1/batch \
  -H 'Content-Type: application/json' \
  -d '{"roots":[{"package_name":"app","constraint":"^2.0.0"},{"package_name":"lib-b","constraint":"1.x"}]}'
```

每个根包独立解析。顶层响应包含 `results`、`succeeded` 和 `failed`；单项成功时包含 `tree`，失败时包含 `error`，一个根包失败不会中断其他根包。

### 检索与分页

```sh
curl -sS 'http://127.0.0.1:8080/v1/search/packages?query=lib&page=1&per_page=20'
curl -sS 'http://127.0.0.1:8080/v1/search/versions?package_name=lib-b&state=active&version=1.2&page=1&per_page=20'
```

分页响应包含 `items`、`total`、`page`、`per_page` 和 `page_count`。`page` 默认是 1，`per_page` 默认是 20，最大是 100。版本状态过滤值只能是 `active` 或 `yanked`。

## 版本约束

服务支持以下约束形式：

- 精确版本：`1.2.3` 或 `=1.2.3`。
- 比较运算：`>1.0.0`、`>=1.0.0`、`<2.0.0`、`<=2.0.0`。
- Caret 与 Tilde：`^1.2.3`、`~1.2.3`。
- 通配符：`*`、`x`、`1.x`、`1.2.x`。
- 空字符串：匹配任意版本。
- 空白连接的 AND 条件：`>=1.0.0 <2.0.0`。
- `||` 连接的 OR 条件：`^1.0.0 || ^2.0.0`。

解析只读取 `active` 版本。若多个稳定版本满足条件，选择 SemVer 优先级最高者；只有在没有匹配的稳定版本时才会选择匹配的最高预发布版本。无候选版本会返回约束冲突，依赖图出现环时会返回循环依赖冲突。

## 错误响应

错误统一使用 JSON：

```json
{
  "error": {
    "code": "invalid_version",
    "message": "invalid semantic version: ..."
  }
}
```

主要 HTTP 状态语义：

- `400 Bad Request`：JSON、版本、约束、包名、过滤状态或批量根列表无效。
- `404 Not Found`：指定包或版本不存在。
- `409 Conflict`：重复发布、重复撤回、循环依赖或没有满足约束的版本。
- `422 Unprocessable Entity`：版本声明了对自身包的依赖。
- `500 Internal Server Error`：未分类的内部错误。
- `503 Service Unavailable`：健康检查无法访问存储。

## Docker

项目根目录的 `Dockerfile` 使用 Go 1.22 Alpine 多阶段构建，并以非 root 用户运行最终镜像：

```sh
docker build -t semver-resolver .
docker run --rm -p 8080:8080 \
  -v semver-resolver-data:/app/data \
  semver-resolver
```

构建指定平台的镜像：

```sh
docker buildx build --load --platform linux/amd64 -t semver-resolver:amd64 .
docker buildx build --load --platform linux/arm64 -t semver-resolver:arm64 .
```

仓库还提供 `benzhi.Dockerfile` 和 `build_benzhi_docker.sh`，用于构建保留完整 Go 工具链并默认进入 Bash 的开发容器：

```sh
./build_benzhi_docker.sh semver-resolver linux/amd64
docker run --rm -it semver-resolver:latest
```

## 项目结构

```text
cmd/server/          程序入口、配置装配和 HTTP 服务启动
internal/config/     环境变量配置
internal/domain/     包、版本、依赖和审计领域模型
internal/semver/     SemVer 解析、比较和约束匹配
internal/resolver/   候选选择、依赖树展开、循环检测和选择明细
internal/feature/    锁文件、报告和批量结果模型
internal/service/    输入校验与业务编排
internal/store/      Store 接口、SQLite 实现、迁移和查询
internal/httpapi/    路由、处理器、JSON 响应和错误映射
scripts/             端到端冒烟测试脚本
```

服务启动时执行幂等的内嵌迁移，创建 `packages`、`versions`、`dependencies` 和 `audit_logs` 表。核心依赖方向为 HTTP 层到服务层，再到解析器和存储层；SemVer 模块保持为不依赖数据库的纯计算实现。
