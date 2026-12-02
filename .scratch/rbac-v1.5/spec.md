# RBAC Admin v1.5 规格：代码生成器增强

Status: ready-for-agent
Category: enhancement

## Problem Statement

v1.4 的生成器只产出单表 CRUD（ADR-0024–0026）。二次开发者一旦遇到主子表、树形数据、Excel 导入导出或批量操作，仍要手写——而这几类恰是后台管理最常见的形态；手写会重新引入 v1.4 想消除的偏差：漏权限码、脱敏不一致、数据权限漏接。

同时，v1.4 有一个已确认的缺口：`dataScope: dept` 的生成模块，scope 描述符按 `created_by` / `dept_id` 过滤（`scope.go.tmpl`），但生成的 create / update 从不写这两列；新建记录在 DEPT / SELF 范围下不可见。

v1.5 把四项能力纳入生成器，并补上数据权限的创建侧。

## Solution

- 规格升 `version: 2`，新增 `details`、`tree`、`batchField`、`import`、`export`；`version: 1` 规格继续被接受，行为不变。
- 四项能力不任意组合，按矩阵生成；非法组合由 `validate` 报错。
- 新语义抽成 admin 的共享运行时包，生成代码只做装配与字段映射。
- 补数据权限创建侧；导入与批量改用汇总审计。
- 仍不生成建表 DDL、不生成模块测试、不进生产镜像。

## User Stories

1. As a 二次开发者, I want 用一个主表规格声明 1–3 张子表, so that 主子表模块不用手写聚合保存。
2. As a 二次开发者, I want 重复保存主子表时保留子表行 id, so that 关联数据与审计历史不断裂。
3. As a 二次开发者, I want 树表模块自带层级查询、防环与删除保护, so that 不用每次手抄 dept 的实现。
4. As a 二次开发者, I want 生成的模块直接支持 Excel 导入导出, so that 运营数据进出不用另写脚本。
5. As a 二次开发者, I want 生成的模块支持批量删除与批量改状态, so that 列表页具备最基本的高效操作。
6. As a 二次开发者, I want 非法能力组合在生成前就报错, so that 不会产出半套代码。
7. As an 管理员, I want 导入失败时看到逐行错误, so that 能修好表格重传。
8. As a 管理员, I want 导入要么全成功要么全不写, so that 不会留下半批数据。
9. As a 安全负责人, I want 数据权限模块创建时显式选择部门并校验范围, so that 新建记录不会脱离数据权限。
10. As a 安全负责人, I want 导出默认遮蔽敏感字段, so that 批量外带不会绕过脱敏。
11. As an 审计员, I want 导入、导出、批量各留一条汇总审计, so that 批量动作可追溯且不产生成百上千条噪声。
12. As a 兼容性负责人, I want v1 规格继续生成原样产物, so that 已有模块无需迁移。
13. As a 前端开发者, I want 新能力自动接入现有动态路由与权限显隐, so that 不用改集中路由表。

## Implementation Decisions

### 1. 能力组合矩阵

| 模块形态 | 主子表 | 树表 | 导入 | 导出 | 批量 |
| --- | --- | --- | --- | --- | --- |
| 单表 | — | 可选 | 可选 | 可选 | 可选 |
| 树表 | — | 必有 | 不生成 | 可选 | 可选 |
| 主子表 | 1–3 个子表 | 不支持 | 不生成 | 不生成 | 不生成 |

- 树表的批量删除逐行复用单条规则：有子节点即整批失败。
- 主子表只生成聚合 CRUD 与级联删除，不组合树、导入导出与批量。
- 非法组合（如树表 + 导入、主子表 + 批量）由 `validate` 报错。

### 2. 规格 v2

顶层新增键，按能力组合分别声明：

```yaml
# 单表 + 导入导出 + 批量
version: 2
module: notice_type
table: sys_notice_type
route: /notice-types
permissions: [notice_type:list, notice_type:create, notice_type:update, notice_type:delete]
dataScope: dept
audit: true
import: true
export: true
batchField: status
fields: [...]
```

```yaml
# 树表 + 导出 + 批量（不能组合导入）
version: 2
module: dept_level
table: sys_dept_level
route: /dept-levels
permissions: [dept_level:list, dept_level:create, dept_level:update, dept_level:delete]
tree:
  parentColumn: parent_id
export: true
batchField: status
fields: [...]
```

```yaml
# 主子表（不能组合树、导入导出、批量）
version: 2
module: notice_type
table: sys_notice_type
route: /notice-types
permissions: [notice_type:list, notice_type:create, notice_type:update, notice_type:delete]
details:
  - table: sys_notice_item
    foreignKey: notice_id
    fields:
      - {column: title, label: 标题, control: input, required: true, maxLength: 64, list: true, form: true}
      - {column: sort, label: 排序, control: number, list: true, form: true}
fields: [...]
```

- `version: 2` 才允许新键；`version: 1` 规格只要不含新键就保持原产物，一旦出现新键 `validate` 报错、`generate` 拒绝，不静默忽略。
- `init` 对 `tree` / `details` / `batchField` / `import` / `export` 默认关闭，不猜测。`details` 先由开发者写 `table` 与 `foreignKey`，`init --refresh` 再从子表推断 `fields` 并按顶层同一套规则补默认值；不新增子命令或专用 flag。
- `validate` 检查：`tree.parentColumn` 存在、`details[].foreignKey` 存在、子表未被仓库内其他规格占用、`batchField` 指向字典 / switch / 枚举字段、导入导出列可映射、同一规格内 `label` 不重复、能力组合合法；未在 `fields` / `details[].fields` 中列出的非系统列视为隐藏，生成器不写它。
- 漂移：`init --refresh` 对 v2 键保留已设值，只合并表结构变化；`details` 引用的子表删列需显式确认；未确认漂移时 `generate` 拒绝，`--force` 才继续。

### 3. 主子表

- 一个模块只支持一层：主表 + 1–3 张子表，不支持孙表；子表不生成独立模块、路由、菜单、权限码与列表页，代码与类型放进主模块包。
- `details[].foreignKey` 必须显式声明，不依赖数据库外键约束；外键列在表单与列表中自动隐藏，保存时自动填值。
- 保存语义：create / update 请求携带 `details` 数组，服务端在一个事务内按 `id` diff——有 id 的更新、无 id 的插入、缺失的删除（子表有 `deleted_at` 则软删）；子表校验失败整单回滚。子表脱敏字段为空时保留原值，与单表 update 一致。
- 删除主表在同一事务内级联删除子表，尊重软删。
- 审计：一次保存只写一条主表审计（`<module>.create` / `.update`），detail 记录各子表增、改、删数量；删除写 `<module>.delete`。子表不单独写审计。
- 生成布局：子表 service 与类型各一个文件、与主表同包（`service/<master>/<child>.go`）；api 载荷集中在 `api/<master>/v1/`；controller 仍一个文件。
- 前端：主表表单/详情内用页签展示子表，页签顺序按 `details` 声明顺序；子表为可编辑表格，可增删行；子表有 `sort` 列时按它排序，否则按 id。

### 4. 树表

- 邻接表 `parent_id`，不引入 path / level 列；根值由列可空性决定：`NOT NULL` 用 `0`，可空用 `NULL`。
- 新增 / 修改时沿祖先链校验，拒绝把节点挂到自己子树下；失败返回 `VALIDATION_TREE_CYCLE`（422）。
- 删除仍有子节点的行直接拒绝，返回 `RBAC_TREE_HAS_CHILDREN`（409），不级联。
- `GET /<route>/tree` 返回嵌套 `children`，按排序列再按 id 升序，全量、不分页、不设节点上限（面向管理端规模，文档注明）；原分页列表保留。
- 数据权限：先按范围过滤行，再建树；父节点不可见的子节点提升为根。
- 规格键 `tree: {parentColumn: parent_id}`；父节点列自动作为表单字段（树形选择控件），列表默认隐藏；前端用 `el-table` 的 `tree-props` 渲染。
- 树表默认不生成导入；导出按平铺输出，额外带原始 `parent_id` 列。

### 5. 导入导出

- 只支持 `.xlsx`；Go 侧使用 `github.com/xuri/excelize/v2`，前端不引入 xlsx 库。
- 同步处理：导入 ≤5,000 行且 ≤10 MB；导出 ≤10,000 行；超限直接报错，不排队。
- 导出走文件流 + `Content-Disposition`，文件名 `<module>_<YYYYMMDDHHmmss>.xlsx`；应用当前筛选与数据权限。
- 导出列取 `list: true` 的字段，表头用 `label`；字典与状态输出标签，时间用 `YYYY-MM-DD HH:mm:ss`；敏感列默认遮蔽，明文导出需 `sensitive:view` 并写审计；无权限时输出遮蔽值而非空列。无数据也生成只有表头的文件。
- 导入走 multipart：表头按 `label` 精确匹配、顺序无关；缺必需列报错，未知列忽略；字典字段接受 label 或 value，switch / 状态接受 `1/0` 与 `启用/禁用`，日期接受 Excel 日期单元格与 `YYYY-MM-DD HH:mm:ss`；整行全空跳过；错误行号用 Excel 行号（表头为第 1 行）。
- 导入单事务、全有或全无：任一行失败则一行都不写，返回前 100 条 `{row, column, message}` 与 `totalErrors`；只插入不更新，唯一键冲突按行报错；重复键不加额外锁。
- 导入列不含 id、时间戳与软删字段；`dataScope: dept` 模块的部门列参与导入并按第 7 节校验。
- `GET /<route>/import-template` 只在 `import: true` 时生成，输出只含表头的模板。
- 审计：每次导入或导出一条汇总记录，动作 `<module>.import` / `<module>.export`，在事务提交后写；detail 记录成功数量。

### 6. 批量

- 只做批量删除与批量更新一个 `batchField` 声明的字典 / switch / 枚举字段；批量更新值必须来自该字段的可选值。
- 单次 ≤500 条，超限返回 `VALIDATION_BATCH_SIZE`（422）；整批一个事务，任一行失败全部回滚。
- 每行走与单条相同的校验、数据权限与删除规则；树表节点有子节点时整批失败。
- 审计：整批一条汇总记录，动作 `<module>.batch_delete` / `.batch_update`，detail 记录数量与受影响 id（最多前 100 个），事务提交后写。
- 前端：列表加 selection 列与工具栏按钮，按权限显隐；批量更新弹窗从字典取值。

### 7. 数据权限创建侧修复

- `dataScope: dept` 的模块必须把 `dept_id` 声明为表单字段（部门选择控件）；缺少时 `validate` 报错。
- create 时 `created_by` 写当前用户；`dept_id` 取表单值，并通过 `scope.Service.Resolve` 校验在操作者数据范围内（`ALL` 放行）。
- 导入时部门列按同样规则校验：接受部门 id 或唯一部门名称，名称重复时按行报错；批量更新不得修改 `dept_id` / `created_by`。
- update 不改变这两列。

### 8. 共享运行时包

在 `app/admin/internal/service/` 下新增：

| 包 | 职责 |
| --- | --- |
| `aggregate` | 主子表 diff 保存、级联删除、审计摘要 |
| `tree` | 祖先链防环、全量行建树、孤儿提升 |
| `sheet` | xlsx 解析与生成、模板、类型 / 字典转换 |
| `batch` | 批量执行、事务包裹、汇总审计 |

- 生成代码只做装配与字段映射，不内联这些语义。
- 四个包进 admin 单元与集成测试；手写模块本期不改用。

### 9. 路由、权限码与业务码

- `GET /<route>/tree`：复用 `<module>:list`。
- `GET /<route>/export`：`<module>:export`。
- `GET /<route>/import-template`、`POST /<route>/import`：`<module>:import`。
- `POST /<route>/batch-delete`：`<module>:delete`。
- `POST /<route>/batch-update`：`<module>:batch`。
- `permissions` 仍写基础四码；生成器按开关自动追加 `:import` / `:export` / `:batch`，随种子幂等写入；不新增菜单，前端按钮按权限码显隐。
- 新增业务码：`VALIDATION_IMPORT_ROWS`、`VALIDATION_EXPORT_ROWS`、`VALIDATION_BATCH_SIZE`、`VALIDATION_TREE_CYCLE`（422），`RBAC_TREE_HAS_CHILDREN`（409）；沿用 `DOMAIN_REASON` 规范。
- 校验失败的响应沿用 `{code, message, data}`；`data.errors` 为前 100 条 `{row, column, message}`，并给 `totalErrors`。

### 10. 前端交互

- 批量：selection 列 + “批量删除 / 批量更新”工具栏；更新弹窗从字典取值。
- 导入：`el-upload` 选文件后直接提交，成功后刷新列表；失败弹窗用表格展示逐行错误；导入对话框提供模板下载。
- 导出：按当前筛选请求文件流下载。

### 11. 生成文件与所有权

- 新增模板：`detail_service.go.tmpl`（主子表子表）、`sheet.go.tmpl`（导入导出装配）、`batch.go.tmpl`（批量装配）；`api.go.tmpl`、`controller.go.tmpl`、`service.go.tmpl`、`view.vue.tmpl`、`client.ts.tmpl` 增加分支。
- 所有权沿用 v1.4：“脚手架一次”= api、controller、service、视图、子表 service；“生成器拥有”= 路由注册、种子、scope、前端 client。分类写在模板元数据里。
- 扩展点（ADR-0025）不变；生成器仍只写新文件与注册文件。

### 12. 文档与交付

- 新增 ADR-0027「代码生成器 v2：聚合、树、导入导出与批量语义」；ADR-0024/0025/0026 不改。
- 更新 `docs/codegen.md`（新规格键与产物）、`docs/api-conventions.md`（v1.5 端点与业务码）、`docs/testing.md`（双库验收证据）、`docs/roadmap.md`（v1.5 已交付小节）。
- 在 `feat/rbac-v1.5-codegen` 分支上按 6 张票推进：01 规格 v2、运行时包骨架与数据权限修复；02 主子表；03 树表；04 导入导出；05 批量；06 文档、golden 与双库验收。每张票一个 PR 合入 feature 分支，最后整体 PR 到 main（v1.4 合并之后）。

## Testing Decisions

- **单元**：规格加载与校验（v1/v2、能力组合、`validate` 新规则）、`init` 默认推断、类型 → 控件映射、命名映射、漂移 diff、模板覆盖优先级。
- **共享包**：`aggregate` 的 diff / 级联 / 脱敏空值保留，`tree` 的防环 / 建树 / 孤儿提升，`sheet` 的表头匹配 / 取值转换 / 全有或全无，`batch` 的上限 / 回滚 / 汇总审计。单元测试 + admin 集成测试各覆盖一次。
- **golden**：新增主子表 fixture（主表 + 2 个子表，含软删与时间戳）与树表 fixture；单表 fixture 扩展导入、导出与批量的产物；模板改动会显式失败。
- **反查**：同一套测试体在 MySQL 8 与 PostgreSQL 17 上各跑一次，按 `TEST_DATABASE_DSN` 选驱动，不为方言 fork。
- **编译**：生成输出通过 `gofmt`、`go build ./app/admin/...`；前端 `vue-tsc --noEmit`。
- **人工端到端**：MySQL 与 PostgreSQL 各跑一遍——生成、迁移、种子、登录、主子表增改删、树层级与删除保护、导入失败回滚与成功、导出脱敏、批量回滚；证据记入 `docs/testing.md`。
- 仍不生成模块测试；CLI 失败路径（非法组合、非法 `batchField`、缺部门字段、超限）全部有测试。
