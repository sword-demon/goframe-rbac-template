# 01: 规格 v2、运行时包骨架与数据权限修复

**What to build:** 让生成器读得懂 v2 规格并拒绝非法状态，同时把 v1.4 的数据权限创建侧缺口补上；为后续四张票建好共享运行时包骨架。本票不产出任何新能力的完整切片。

**Blocked by:** None (v1.4 合并后即可开始).

**Status:** resolved
**Category:** enhancement

- [x] `spec.Spec` 支持 `details` / `tree` / `batchField` / `import` / `export`；v1 规格的产物逐字节不变。
- [x] v1 规格出现新键时 `validate` 报错、`generate` 拒绝，不静默忽略。
- [x] `validate` 覆盖组合矩阵、`parentColumn` / `foreignKey` 存在性、子表占用、`batchField` 类型与 label 唯一。
- [x] `init --refresh` 能从 `details[].table` 推断 `fields`，并保留用户已设值。
- [x] `dataScope: dept` 模块缺少部门表单字段时 `validate` 报错。
- [x] create 写 `created_by`，`dept_id` 校验在操作者数据范围内；update 不改这两列；admin 集成测试覆盖 DEPT / SELF / ALL。
- [x] 新增 `aggregate` / `tree` / `sheet` / `batch` 四个包的骨架（包文档 + 可编译占位 API），不改变现有模块行为。
- [x] `gofmt -l app` 无输出、`go vet ./...`、`go test ./...` 通过。

## Answer

- 规格与校验（`app/codegen/internal/spec`）：
  - `Spec` 新增 `details`（`table` / `foreignKey` / `fields`）、`tree`（`parentColumn`）、`batchField`、`import`、`export`；`HasNewKeys()` 用于 v1 守卫。
  - `validate`：v1 规格出现任一 v2 键即报错；`ValidateAll(s, table, children, others)` 覆盖能力组合矩阵（单表全能力；树表支持 `export`/`batch`、不支持 `import`；主子表只支持聚合 CRUD）、`parentColumn` 与 `foreignKey` 存在性及整型、子表占用（`others`）、子表 ≤3、`batchField` 类型与 label 唯一、字段 label 唯一；`detail.foreignKey` 自动纳入子表字段集，不再误报漂移。
  - `dataScope: dept` 且 `version: 2` 时必须声明 `dept_id` 字段并带 `control: dept` + Form；`created_by` 不允许出现在表单。
- 漂移与刷新（`drift.MergeAll` / `cli`）：
  - `MergeAll` 对子表列加前缀、跳过 `tree.parentColumn` 与 `details[].foreignKey`；`init --refresh` 通过 `loadChildTables` 加载子表并推断 `details[].fields`，保留用户已设 label/control 等值。
- 渲染（`app/codegen/internal/render`）：
  - `FilesWithOverrides` 先调 `ensureCapabilitiesRendered`，声明了尚未实现能力的模块直接拒绝生成（“尚未实现”）。
  - v2 数据权限修复以 `ScopeFix = Version >= 2 && DataScope == "dept"` 为开关：create 写 `CreatedBy: actor.ID`，`dept_id` 经 `container.Scope.AllowsDept(ctx, input.DeptId)` 校验；update 不改 `dept_id`/`created_by`。
  - 部门表单改为导入真实 `DeptNode` 类型与共享 `flattenDepts`（`web/src/utils/tree.ts`），不再本地重复声明接口。
- 共享扩展：`scope.ScopeAllows` 与 `(*Service).AllowsDept` 支持 ALL / DEPT / DEPT_AND_CHILDREN / CUSTOM / SELF，缺身份、未知部门、`dept_id = 0` 一律拒绝。
- 运行时骨架（`app/admin/internal/service/{aggregate,tree,sheet,batch}`）：包文档 + 可编译占位 API；`sheet` 限制 5000 行 / 10 MiB 导入、10000 行导出，`batch` 上限 500 行。
- 自动化验证：
  - `gofmt -l app` 无输出；`go vet ./...`、`go test ./...` 通过。
  - v1 产物逐字节不变：既有 golden 测试 + `TestV1ScopeKeepsOriginalOutput`。
  - MySQL 8 与 PostgreSQL 17 的 admin 集成套件均通过（104.24s / 96.45s），新增 `TestAllowsDeptMatchesResolvedScope` 13 个子用例全绿。
- 留给后续票：能力真正渲染（02–05）、文档与 golden/验收（06）。
