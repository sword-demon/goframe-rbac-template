# 02: 主子表——聚合 CRUD 与级联删除

**What to build:** 对声明了 `details` 的规格生成一个聚合模块：主表 + 1–3 张子表，表单页签内编辑子表，create / update 在一个事务里按 id diff 保存，删除主表级联删除子表；子表没有独立路由、菜单与权限码。

**Blocked by:** 01.

**Status:** resolved
**Category:** enhancement

- [x] 生成物含主表 api / controller / service、子表 service 与类型、视图页签；`gofmt`、`go build ./app/admin/...`、`vue-tsc --noEmit` 通过。
- [x] create / update 在事务内按 id diff：有 id 更新、无 id 插入、缺失删除（有 `deleted_at` 则软删）；子表校验失败整单回滚。
- [x] 子表脱敏字段为空时保留原值，与单表 update 一致。
- [x] 删除主表同事务级联删除子表；一次保存写一条主表审计，detail 记录各子表增 / 改 / 删数量。
- [x] 子表外键列在表单与列表隐藏并自动填值；页签顺序与 `details` 一致；子表有 `sort` 按它排序，否则按 id。
- [x] golden 覆盖主子表 fixture（主表 + 2 个子表、软删、时间戳）；`aggregate` 单测与 admin 集成测试通过。

## Answer

- 运行时（`app/admin/internal/service/aggregate`）：`Save` 在一个事务里按 id diff：有 id 更新、无 id 插入、请求缺失的行删除（`Model.Delete`，有 `deleted_at` 自动软删）；`DeleteChildren` 级联删除。外键由 `Child.Rows` 填入 DO；不属于当前主表或重复的子表 id 返回 `REQUEST_VALIDATION_FAILED`，整个事务回滚。每次保存返回 `Result{Details: []Summary{Table, Created, Updated, Deleted}}`，调用方写一条主表审计。
  - 修复：GoFrame v2.10 `defaultModelSafe = false`，链式方法会改写同一个 model。`storedIDs` 的 `Fields("id")` 曾泄漏到后续 insert，导致数据列被过滤、只插入时间列。现在每个读写操作都从 `child.Model.Clone()` 开始。
- 渲染（`app/codegen/internal/render`）：
  - 主表 api 的 `Item` 与 Create/UpdateReq 带 `[]<Child>Item`/`[]<Child>Req`；controller 提供 `To<Child>Inputs` 与 `to<Child>Items`；service 的 `View`/`CreateInput`/`UpdateInput` 带子表数组，List 批量加载子表并按主表分组。
  - 每个子表生成 `detail_service.go`（ScaffoldOnce）：`<Child>Input`/`<Child>View`、`child<Child>`、`child<Child>Rows`、`load<Child>`。外键由构造排除，不允许出现在子表字段（`validate` 拒绝）；列表/表单均隐藏。有 `sort` 列按 sort、id 排序，否则按 id。脱敏字段回读统一走 mask，无 `sensitive:view` 权限时脱敏；update 时空值置 nil，保留原值。
  - `service.go.tmpl`：Create/Update 包在 `dao.<Master>.Transaction` 内执行主表写入 + `aggregate.Save` + 一次审计；Delete 同事务 `DeleteChildren` + 主表删除；审计 detail 即 `aggregate.Result`。
  - `view.vue.tmpl`：dialog 宽度按是否有子表切换，`el-tabs` 每个子表一个页签（顺序 = `details` 顺序），可增删行，按字段类型渲染控件；`client.ts.tmpl` 输出子表 `Item` 接口。
  - `generate`/`cli`：`EnsureDAO` 变参，主表与全部子表缺 DAO 时一次性 `gf gen dao`。
- 测试与验证：
  - `aggregate` 单测覆盖 id diff、空请求全删、跨主表 id 与重复 id 拒绝。
  - `render.TestFilesForAggregate` 与 golden `testdata/golden/aggregate/**` 覆盖主表 + 2 子表（软删、时间戳、sort、脱敏）；codegen 集成 `TestAggregatePipelineMatchesGolden` 在 MySQL 8 / PostgreSQL 17 上对比同一 golden。
  - admin 集成 `TestAggregateMasterDetailLifecycle` 覆盖创建、排序、update diff、脱敏保留、跨主表回滚、级联删除与审计计数；MySQL 8（105.0s）与 PostgreSQL 17（95.3s）全套通过。
  - `gofmt -l app` 无输出；`go vet ./...`、`go test ./...` 通过；`hack/test-codegen.sh mysql --verify` 生成代码 `go build ./...` 与 `vue-tsc --noEmit` 通过。
