# 语义化版本依赖解析服务 项目文档

## 一、业务目标与真实使用者
本服务是一个纯后端 API 服务，面向软件研发团队与持续集成（CI/CD）流水线，集中管理组件包版本发布与依赖声明，核心落地「依赖解析」与「版本比较」两类能力。真实使用者分为两类：
1. 组件维护者/发布者：提交包名、版本号与依赖声明，发布新版本、撤回错误版本、按包名查询历史版本，并对任意两个版本号进行比较。
2. CI/CD 流水线与构建系统：在构建前提交目标包与依赖声明，由服务返回满足约束的最优完整依赖树；遇到循环依赖或约束冲突时获得明确错误，从而阻断不合法构建。

服务保持 API 服务形态，不提供前端页面，只暴露 JSON 接口；监听端口固定为 8080。

## 二、核心业务闭环
1. 发布：调用方提交包名、semver 版本号与依赖声明 → 服务校验版本符合 SemVer 2.0、依赖不得指向自身、每条版本范围语法正确 → 在同一事务中写入包、版本、依赖与审计日志 → 返回发布结果。
2. 解析：调用方提交根包名与根版本约束 → 服务从已发布且未撤回的版本中，为每个依赖在所有满足约束的候选版本里择优选择（默认取满足约束的最高版本，pre-release 仅当范围内无稳定版时才参与）→ 逐层展开直至完整依赖树 → 返回树形结果；若出现循环依赖或无满足约束的候选，返回结构化错误。
3. 撤回：调用方撤回某版本 → 该版本状态置为 yanked → 写入审计日志；撤回后的版本不再作为解析候选，但历史记录保留。
4. 比较：对任意两个版本号做 SemVer 语义比较，返回小于/等于/大于。
5. 查询：按包名返回历史版本列表，含发布/撤回时间与当前状态。
6. 健康检查：GET /healthz 返回存活状态与 200。

## 三、实体字段和关系
- Package 包：id（主键）、name（唯一，非空，合法包名）、created_at、updated_at。
- Version 版本：id（主键）、package_id（外键 → Package.id）、version（semver 原串）、major、minor、patch（解析后的数值）、pre_release、build（元数据，可空）、state（active/yanked）、published_at、yanked_at（可空）。唯一约束（package_id, version）。
- Dependency 依赖声明：id（主键）、version_id（外键 → Version.id，声明方版本）、package_name（被依赖包名）、constraint（版本范围表达式，如 ^1.2.0）、created_at。
- AuditLog 审计日志：id（主键）、action（publish/yank/update）、package_name、version、actor、detail（JSON 快照）、created_at。

关系：Package 1—N Version；Version 1—N Dependency；发布/撤回等变更 1—N AuditLog。依赖声明通过 package_name + constraint 指向被依赖包，解析时再按包名与范围匹配具体 Version。

## 四、状态流转与约束
Version.state 仅两态：
- active：发布后的默认状态，参与依赖解析候选。
- yanked：撤回后的终态，不可逆、不可重新发布同版本（重复发布返回冲突），不参与解析候选，但保留在历史查询中。

业务约束：
1. 版本号必须符合 SemVer 2.0；非法版本在发布与比较入口均返回 400。
2. 依赖声明中的 package_name 不得等于当前包名（依赖不得指向自身）；版本范围内也不得包含本包，否则返回 422。
3. 每条依赖的范围表达式必须语法正确，支持 ^、~、>、>=、<、<=、=（及组合）、通配 x/*、区间连写与空范围（表示任意版本）；非法范围返回 400。
4. 包名合法（小写字母、数字、-、_、. 等组成的有限规则），非法包名返回 400。
5. 相同（包名, 版本号）重复发布返回 409 冲突；撤回已撤回版本返回 409。
6. 解析时优先选择满足范围约束的最高非 pre-release 版本；仅当范围内无稳定版本时，才在 pre-release 中择优；无候选版本返回约束冲突错误。
7. 解析遇到依赖图环路（含自环与间接环）返回循环依赖错误。

## 五、API 输入输出和错误语义
所有接口返回 JSON；错误统一结构：{"error":{"code":"...","message":"...","details":{...}}}。

- POST /v1/packages/{name}/versions：发布版本。输入 {"version":"1.2.0","dependencies":[{"package_name":"lib-b","constraint":"^1.0.0"}]}；输出 201 与创建的版本对象（含 state=active）。错误：400 非法版本/非法范围/非法包名，409 重复发布，422 依赖自指。
- POST /v1/packages/{name}/versions/{version}/yank：撤回版本。输入 {"actor":"ci"}（可空）；输出 200 与更新后的版本对象（state=yanked）。错误：404 版本不存在，409 已撤回。
- POST /v1/resolve：解析依赖树。输入 {"package_name":"app","constraint":"^2.0.0"}；输出 200 与依赖树（根节点 + children 递归结构，每个节点含 package_name、version、selected 标记）。错误：404 包/版本不存在，409 循环依赖，409 约束冲突（无候选版本），400 范围语法错误。
- GET /v1/compare?left=1.0.0&right=1.0.1：比较版本。输出 200 与 {"result":-1}（小于为 -1、等于为 0、大于为 1）。错误：400 任一版本非法。
- GET /v1/packages/{name}/versions：查询历史版本。输出 200 与按发布时间倒序的版本数组（含 state、published_at、yanked_at）。错误：404 包不存在。
- GET /healthz：输出 {"status":"ok"} 与 200。

错误语义约定：400 参数/格式错误，404 资源不存在，409 状态冲突或解析失败（循环依赖/约束冲突/重复发布），422 业务规则违反（依赖自指），500 内部错误且不泄露内部细节。

## 六、持久化与变更留存
默认使用 SQLite（文件 + WAL 模式），通过 Store 接口抽象，未来可替换为 PostgreSQL 或 MySQL 之一。迁移脚本在启动时执行建表：packages、versions、dependencies、audit_logs，并建立外键与唯一索引。发布、撤回、更新必须与审计日志写入在同一事务内，保证原子性；撤回采用逻辑状态变更而非物理删除，所有历史数据与审计链路完整留存。版本比较与范围匹配等纯计算不落库。

## 七、模块边界
依赖方向自上而下，禁止反向依赖与循环依赖：
- cmd/server/main.go：读取配置、初始化 Store、装配 Service 与 HTTP 路由、启动 8080 端口服务。
- internal/config：环境变量/默认值配置（端口 8080、数据库路径）。
- internal/domain：Package、Version、Dependency、AuditLog 实体与状态常量。
- internal/semver：版本解析、比较、范围解析与匹配，纯函数、无外部依赖。
- internal/resolver：依赖图构建、候选择优、循环检测与冲突判定，仅依赖 semver 与 domain。
- internal/service：应用服务编排，校验输入、调用 store 与 resolver、写审计，是 API 与存储之间的唯一业务入口。
- internal/store：持久化接口定义与 SQLite 实现、迁移脚本、包/版本/依赖/审计的读写。
- internal/httpapi：路由注册、JSON 解析/序列化、参数校验、错误码映射与响应封装。

## 八、关键测试
单元测试必须覆盖：
1. 版本比较：常规大小、pre-release 优先级、build 元数据忽略、0 前缀、非法版本。
2. 约束匹配：^、~、>、>=、<、<=、=、通配 x/*、区间连写、空范围与非法范围。
3. 依赖解析：单一依赖、多级依赖、候选择优（稳定版优先、pre-release 兜底）、无候选版本冲突、循环依赖（直接环与间接环）、yanked 版本排除。
4. 服务层与 HTTP handler：发布校验、重复发布、撤回、比较、历史查询的成功与错误路径。
5. 存储与审计：事务原子性、审计日志留存、唯一约束。

## 九、启动冒烟和验收场景
- 启动冒烟：go build ./... 与 go test ./... 通过；启动服务监听固定 8080；scripts/smoke_test.sh 真实启动服务 → 请求 GET /healthz 确认 200 → 发布 A（依赖 B ^1.0.0）与 B 1.2.0 → 解析 A 得到 B 1.2.0 → 撤回 B 1.2.0 后解析不再选中该版本 → 最后用 trap 清理进程与临时数据文件。
- Dockerfile：多阶段构建，构建阶段使用 golang 镜像，运行阶段使用精简镜像；通过 buildx 同时支持 linux/arm64 与 linux/amd64，并 EXPOSE 8080。
- 验收场景：① 非法 semver 发布返回 400；② 依赖自指返回 422；③ 重复发布返回 409；④ 循环依赖解析返回 409 循环依赖错误；⑤ 约束冲突返回 409 约束冲突错误；⑥ 比较 1.0.0 与 1.0.1 返回 -1；⑦ 撤回后历史查询仍可见且 state=yanked；⑧ 全链路发布→解析→撤回的审计日志完整。

## 十、缺陷注入（1 条 Bug 数据）
本次实现按计划产出 1 条 Bug 数据，注入点建议选在 internal/semver 的约束匹配边界分支（例如 pre-release 在「范围内无稳定版」时的择优判定），使其在特定输入下返回错误候选或错误结果。该缺陷需可由对应单元测试稳定复现，其余功能保持正确；Bug 的修复不改动规模约束。

## 十一、两阶段实施计划
### 初始核心版本（约 1850 行有效代码、24 个生产 .go 文件，落在 1600~2200 行、18~24 个文件范围）
目标：完整可运行的最小闭环，覆盖发布、撤回、解析、比较、历史查询、健康检查与审计。
文件清单（24 个）：cmd/server/main.go；internal/config/config.go；internal/domain/package.go、version.go、dependency.go、audit.go；internal/semver/version.go、compare.go、constraint.go、match.go；internal/resolver/resolver.go、graph.go；internal/service/service.go、errors.go；internal/store/store.go、sqlite.go、migrations.go、packages.go、versions.go、dependencies.go、audit.go；internal/httpapi/router.go、handlers.go、response.go。
该阶段不做锁文件、不做检索、不做批量解析，避免为凑规模而增加空实现或死代码。

### 第一次业务扩写（新增约 1250 行、12 个文件，累计约 3100 行、36 个生产 .go 文件，落在 2600~3800 行、28~40 个文件范围；同时满足验收「>2000 且 <5000 行、>20 且 <50 个文件」）
目标：通过新增真实业务能力完成扩写，而非堆叠包装代码。新增能力：① 依赖树锁定文件（lockfile）生成，输出可复现构建的固定版本清单；② 解析报告，返回每个节点的选中版本、跳过原因与冲突解释；③ 批量解析，一次请求解析多个根包的依赖树；④ 包/版本检索与分页查询。
新增文件清单（12 个）：internal/feature/lockfile.go、report.go、batch.go；internal/service/lockfile.go、report.go、batch.go、search.go；internal/store/search.go；internal/httpapi/lockfile.go、report.go、batch.go、search.go。所有新增能力均通过真实 API 路由调用，被 service 层编排并由 store/resolver 支撑，禁止空实现、无调用模块与无意义包装。

**状态：已完成。** 实际落地文件：上述 12 个新增文件之外，另在内部 resolver 层新增 `internal/resolver/detail.go`（候选择优选细节与跳过原因，供报告复用），并新增对应单元/HTTP 测试与冒烟覆盖。新增 API：
- `POST /v1/lockfile`：输入 `{"package_name","constraint"}`，输出去重、按包名排序的固定版本清单（`generated_at` + `entries[]`）。
- `POST /v1/report`：输出每个解析边的 `selected` 版本、`reason`（highest_stable/pre_release_fallback）与 `skipped[]`（constraint_mismatch/pre_release_not_preferred/superseded）。
- `POST /v1/batch`：输入 `{"roots":[{"package_name","constraint"}...]}`，逐根独立解析，失败以 `error` 字段按条返回而非整体中断。
- `GET /v1/search/packages?query=&page=&per_page=`：按名模糊匹配 + 分页，返回 `{items,total,page,per_page,page_count}`。
- `GET /v1/search/versions?package_name=&state=&page=&per_page=`：跨包按状态过滤 + 分页，最新在前。

代码质量与规模约束：不得用重复代码、死代码、空实现、无调用模块或无意义包装凑行数；每个生产文件、类型和函数都必须服务于文档中的真实业务路径，并由 API、业务服务、后台任务或启动流程实际使用。
