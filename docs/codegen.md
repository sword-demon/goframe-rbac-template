# 代码生成器

> v1.5 已落地：在 v1.4 的单表 CRUD 之上增加主子表、树表、导入导出与批量操作；MySQL 8 与 PostgreSQL 17 上都完成了反查、golden、生成物编译与端到端验收。
> 完整设计以本文件与 [`.scratch/rbac-v1.5/spec.md`](../.scratch/rbac-v1.5/spec.md) 为准；决策背景见 ADR-0024（开发期 CLI）、ADR-0025（扩展点注册）、ADR-0026（规格与表结构分离）、[ADR-0027](adr/0027-codegen-v2-composition-and-shared-runtime.md)（v2 组合与共享运行时）。

## 它做什么

对着一个**已存在的表**生成单表 CRUD 的完整垂直切片：

- Go：`api` 载荷、`controller`、`service`、路由注册、菜单与权限种子。
- Vue：视图、API client 与类型。
- DAO / DO / entity 不生成，交给 `gf gen dao`。

## 它不做什么

- 不生成建表 DDL —— 迁移仍是 schema 的唯一来源。
- 不生成测试、不做 admin 内的运行期页面。
- 不支持文件上传；主子表、树表、导入导出与批量操作见下方「v1.5 能力」。
- 不进入任何生产镜像。

## 前提

1. 表已经通过迁移建好并应用。
2. `app/codegen` 位于仓库根，按 `go.mod` 定位 root。
3. DSN 取 `DATABASE_DSN`；没有则读 `app/admin/manifest/config/config.yaml`。**不读** `app/admin/hack/config.yaml`。
4. 链接的 scheme 决定方言：`mysql:`（MySQL 8，information_schema）或 `pgsql:` / `postgres:` / `postgresql:`（PostgreSQL 17，pg_catalog）。两种写法都接受 GoFrame 链接（`pgsql:user:pass@tcp(host:port)/db`）和 URL（`postgres://user:pass@host:port/db`）。

## 命令

```bash
# 1. 从表生成规格初稿（交互式，--yes 接受全部默认）
go run ./app/codegen init --table sys_notice_type

# 2. 生成代码（--dry-run 只打印将写的文件，--force 覆盖“脚手架一次”的文件）
go run ./app/codegen generate --module notice_type
go run ./app/codegen generate --module notice_type --dry-run
go run ./app/codegen generate --module notice_type --force

# 3. 校验规格与活表是否漂移
go run ./app/codegen validate --module notice_type

# 4. 表结构变了：合并新列（保留已有设置），确认删列后显式删除
go run ./app/codegen init --refresh --module notice_type
go run ./app/codegen init --refresh --drop-columns --module notice_type
```

`generate` 发现 `app/admin/internal/dao/<table>.go` 缺失时调用 `gf gen dao`；`gf` 不可用则报错并给出命令。写入完成后自动执行 `go build ./app/admin/...`，编译失败即返回非零；前端不自动执行，验收脚本负责 `npm run typecheck`（见「测试」）。

## 模块规格

位置：`app/admin/manifest/codegen/<module>.yaml`。提交进仓库，是生成与重生成的事实源。

```yaml
version: 1
module: notice_type
table: sys_notice_type
route: /notice-types
menu:
  name: 通知类型
  parent: menu:system
  icon: Bell
  sort: 20
dataScope: dept        # "" | dept
audit: true
permissions:
  - notice_type:list
  - notice_type:create
  - notice_type:update
  - notice_type:delete
fields:
  - column: name
    label: 名称
    control: input     # input | textarea | number | switch | select | datetime
    list: true
    form: true
    query: like        # "" | eq | like | between
    required: true
    maxLength: 64
  - column: level
    label: 级别
    control: select
    dict: notice_level
    list: true
    form: true
    query: eq
  - column: phone
    label: 联系电话
    control: input
    mask: phone        # phone | email | id_card | bank_card | address
    list: true
    form: true
  - column: status
    label: 状态
    control: switch
    list: true
    form: true
    query: eq
  - column: published_at
    label: 发布时间
    control: datetime
    list: true
    form: false
    query: between
  - column: remark
    label: 备注
    control: textarea
    list: true
    form: true
```

- `created_at` / `updated_at` / `deleted_at` 自动隐藏；表有 `deleted_at` 走软删除，没有就硬删除。数据权限与审计用的 `dept_id` / `created_by` 列不需要写进 `fields`。
- 必填由表结构推导：`NOT NULL` 且没有默认值才是必填；有默认值的列在 `init` 后可选，生成代码把默认值写进请求 tag（`d:"…"`）和前端表单初值。规格里的 `required` / `maxLength` 覆盖表推导值，后端 tag 与前端规则同源。
- 可为空的业务列会被 `validate` 拒绝：`gf gen dao` 会把它们映射成指针，当前模板没有指针分支。请在表上改为 `NOT NULL` 并给默认值（时间字段除外）。
- 查询算子写在规格里，不从列类型猜：
  - `eq` → 单值参数，字典字段渲染下拉；
  - `like` → 去空白后 `%keyword%`；
  - `between` → `<field>Start` / `<field>End` 两个参数，只适用于时间字段，视图渲染两个日期时间选择器。
- 字典字段用 `control: select` + `dict: <code>`；控件与 `dict` 必须成对出现，空字典不会伪造选项。列表显示字典标签，表单与筛选使用字典值。
- `mask` 只适用于字符串字段。列表默认遮蔽；拥有 `sensitive:view` 时返回明文并写 `<module>.sensitive.view` 审计。编辑表单不回填脱敏值，留空表示保持不变，避免把掩码写回库。
- `dataScope: dept` 要求表中有 `dept_id`（生成器按它过滤），可选 `created_by`（SELF 范围按它过滤；没有该列时 SELF 范围看不到任何行）。生成器额外产出 `internal/service/scope/generated_<module>.go` 登记描述符。
- `audit: true` 时 create / update / delete 各写一条 `<module>.create|update|delete` 审计；默认关闭。
- `validate` 报告新增/删除列；`init --refresh` 合并新列并保留用户设置，不自动删列（票 04）。

## v1.5 能力

v1.5 的规格写 `version: 2`。`details`、`tree`、`import`、`export`、`batchField` 出现在 `version: 1` 的规格里会被 `validate` 拒绝；`version: 1` 的单表规格原样继续生成。

```yaml
version: 2
module: contact
table: sys_contact
batchField: status   # 必须是 switch 或 dict 字段；省略则不生成批量端点
import: true         # 省略或 false 则不生成
export: true
```

- **主子表**：`details` 声明最多 3 张子表，每张给出 `table`、`foreignKey` 与字段。保存时按 diff 增改删，主表删除级联子表，审计记一条摘要。子表不能与树、导入、导出或批量组合，也不能被另一个模块占用。
- **树表**：`tree.parentColumn` 指向本表的整数父节点列。生成 `GET /<route>/tree`（复用 `<module>:list`）；移动时校验祖先链，成环返回 `VALIDATION_TREE_CYCLE`（422）；节点仍有子节点时删除返回 `RBAC_TREE_HAS_CHILDREN`（409）。树表不能组合导入。
- **导入导出**：`import: true` 生成 `GET /<route>/import-template` 与 `POST /<route>/import`（权限 `<module>:import`），整批一个事务，任一行失败全部回滚，逐行错误放在响应 `data.errors`（最多前 100 条）并带 `totalErrors`；行数超限返回 `VALIDATION_IMPORT_ROWS`（422）。`export: true` 生成 `GET /<route>/export`（权限 `<module>:export`），按当前筛选输出，超限返回 `VALIDATION_EXPORT_ROWS`（422），脱敏字段按列表同样的规则遮蔽。
- **批量**：`batchField` 生成 `POST /<route>/batch-delete`（复用 `<module>:delete`）与 `POST /<route>/batch-update`（权限 `<module>:batch`，值只能取该字段的可选值）。单次超过 500 条返回 `VALIDATION_BATCH_SIZE`（422）；整批一个事务，任一行失败全部回滚；提交后写一条 `<module>.batch_delete` / `.batch_update` 汇总审计，detail 记数量与最多前 100 个 id。树表的批量删除沿用「有子节点则整批 409」。
- **数据权限**：`version: 2` 且 `dataScope: dept` 时，`dept_id` 必须声明为 `control: dept` 的表单字段，否则 `validate` 报错。create 与导入写入 `created_by`（当前用户）和 `dept_id`（表单值，并校验在操作者数据范围内）；update 与批量更新不改这两列。
- 权限种子仍写基础四码，生成器按开关追加 `<module>:import` / `:export` / `:batch`，不新增菜单；前端按钮按权限码显隐。

能力组合、缺部门字段、非法 `batchField`、子表超过 3 张都是硬错误：`validate` 返回 1，`generate` 拒绝写入，`--force` 不能绕过。

v1.5 额外的产物（归属沿用下表，脚手架一次的存在即跳过）：

| 文件 | 何时生成 | 归属 |
| --- | --- | --- |
| `app/admin/internal/service/<pkg>/<detail>.go` | 每张子表一个 | 脚手架一次 |
| `app/admin/internal/service/<pkg>/sheet.go` | `import` 或 `export` | 脚手架一次 |
| `app/admin/internal/service/<pkg>/batch.go` | 声明了 `batchField` | 脚手架一次 |

## 命名映射

以 `sys_notice_type` 为例：

| 产物 | 值 | 规则 |
| --- | --- | --- |
| 模块码 / 规格文件名 | `notice_type` | 去 `sys_` 前缀，保留下划线 |
| 权限码 | `notice_type:list` / `:create` / `:update` / `:delete` | 与现有 `job:list` 同风格 |
| Go 包与目录 | `noticetype` | 去下划线 |
| API 路径 | `/notice-types` | 下划线→连字符，朴素复数，规格可写死 |
| 前端视图 | `views/system/notice-type/index.vue` | 菜单 `component` = `system/notice-type/index` |
| 菜单父节点 | `menu:system`（默认） | 排序缺省追加到末尾 |

## 生成文件与归属

| 文件 | 归属 | 重生成行为 |
| --- | --- | --- |
| `app/admin/api/<pkg>/v1/<pkg>.go` | 脚手架一次 | 存在即跳过，`--force` 覆盖 |
| `app/admin/internal/controller/generated/<pkg>.go` | 脚手架一次 | 存在即跳过，`--force` 覆盖 |
| `app/admin/internal/service/<pkg>/<pkg>.go` | 脚手架一次 | 同上 |
| `web/src/views/system/<kebab>/index.vue` | 脚手架一次 | 同上 |
| `app/admin/internal/boot/generated_<module>.go` | 生成器拥有 | 每次重写 |
| `app/admin/internal/service/scope/generated_<module>.go` | 生成器拥有（opt-in） | 每次重写 |
| `web/src/api/generated/<module>.ts` | 生成器拥有 | 每次重写 |

「生成器拥有」的文件不要手改 —— 改动会在下次生成时丢失；要改行为就改规格或模板。

重生成是幂等的：规格没变时第二次 `generate` 不写任何文件（脚手架一次的文件走 skip，生成器拥有的文件内容相同即跳过），`--dry-run` 一个文件也不写。

## 漂移与刷新

`validate` 逐列比较规格与活表：

- 表新增列 → `drift` 级问题，`generate` 拒绝写入，提示 `init --refresh`。
- 规格里仍有表中已删的列 → `drift` 级问题，`generate` 同样拒绝。
- 漂移不是致命错误：`generate --force` 打印警告后继续，用于临时绕过；正常流程先刷新规格。
- 版本、模块、路由、权限等硬错误任何情况下都阻止生成，`--force` 也不例外。

`init --refresh --module <m>` 重新读取活表并合并：

- 保留现有字段的全部设置（label、control、maxLength、list/form/query、dict、mask）和头部选择（route、menu、permissions、dataScope、audit）。
- 新列按表顺序追加为推导字段，打印 `add <col>`。
- 表已删的列默认保留并打印 `keep <col>（表已删列；确认后加 --drop-columns）`，绝不静默移除；确认后 `--refresh --drop-columns` 删除并打印 `drop <col>`。
- `--refresh` 需要 `--module`（表名从规格读取）；`--drop-columns` 单独使用会报错。加 `--dry-run` 只打印合并结果不写文件。

## 扩展点（一次性改造）

- **路由**：`cmd.go` 里加一行 `generated.Bind(group)`；生成模块通过 `init` 收集。生成模块是叶子模块，controller 自行构造 service，不改 `container.go`。
- **种子**：`internal/boot/seed_hooks.go` 声明 `generatedSeeders` 与 `RegisterSeeder`；生成文件放 `internal/boot/generated_<module>.go`，package `boot`，从 `init` 调用 `RegisterSeeder`。既有种子事务按注册顺序执行，首个错误回滚。
- **数据权限**：`scope` 包留 `registerScope` / `lookupScope` 收集点；只有规格声明 `dataScope: dept` 时才生成描述符。
- **前端**：`catalog.ts` 静态 catalog 优先，`import.meta.glob('../views/system/*/index.vue')` 只兜底生成模块约定目录；`dynamic.ts` 经 `componentForMenu` 取组件，未安装的生成路径由 guard 返回 403。

## 安全语义

- 生成模块的每个接口都在 handler 内调用 `authz.Require`，权限码为四个固定动作。
- 脱敏字段默认遮蔽；`sensitive:view` 才返回明文，并始终写审计。
- `dataScope: dept` 与 `audit: true` 都是显式开关，默认关闭。
- 唯一键冲突走现有 `dberr` 映射为 `CodeConflict`。

## 模板

- Go `text/template` + `go:embed`，每个产物一个命名模板。
- 覆盖：`app/codegen/overrides/` 放同名文件（如 `api.go.tmpl`）即可替换内置模板，不需要改代码；目录不存在时忽略，模板解析失败则整次生成报错不写文件。
- 代码内维护「模板名 → 输出路径」映射；分类（脚手架一次 / 生成器拥有）写在模板元数据里。

## 类型映射

| SQL 类型 | 控件 |
| --- | --- |
| `INT` / `BIGINT` / `SMALLINT` | number |
| `VARCHAR` / `CHAR` | input |
| `TEXT` | textarea |
| `BOOLEAN` / `TINYINT(1)` / 状态类 | switch |
| 任意字符串列（规格声明 `dict`） | select |
| `DATE` / `DATETIME` / `TIMESTAMPTZ` | datetime（只出现在列表，生成器不写时间字段） |
| `JSON` / `JSONB` | textarea |
| 未知 | input + 警告（不猜） |

两个方言的物理类型名都映射到同一套 `schema.Kind`（`bigserial`/`int8`、`bpchar`、`numeric`、`timestamptz` 等 PostgreSQL 拼写与 MySQL 等价类型同组），所以模板、控件和 `dict`/`mask` 规则完全共享。反查层把方言差异归一化后再交给规格推导：

- 默认值去掉类型转换（`'abc'::character varying` → `abc`、`1::smallint` → `1`）；序列默认（`nextval(...)` / identity）视为自增而不是默认值。
- 数值默认值统一成最短字面量（MySQL 的 `0.00` 与 PostgreSQL 的 `0` 都变成 `0`），避免两个方言生成不同的 `d:` 标签与表单初值。
- 字符长度取 `atttypmod - 4`，与 MySQL 的 `CHARACTER_MAXIMUM_LENGTH` 对齐；非字符类型为 0。
- 表/列注释分别取自 `obj_description` 与 `col_description`，与 MySQL 的 `TABLE_COMMENT`/`COLUMN_COMMENT` 同义。

## 测试

- golden：最小表 `sys_demo`、富表 `sys_notice_type`、主子表 `contract`（主表 + 2 张子表）、树表 `category`、以及带导入导出与批量的单表 `contact`，五个 fixture 的全部产物外加 `manifest.txt`（路径 + 归属策略）。模板或归属改动会逐字节失败，确认后用 `go test ./app/codegen/internal/render/ -run Golden -update` 重写。
- 反查与管线：MySQL 8 与 PostgreSQL 17 同一套测试体（`TEST_DATABASE_DSN` 的 scheme 选方言、DDL 与反查器）。`app/codegen/integration` 从活表反查、推导规格、渲染并与 golden 比较；`sys_demo` 的推导结果还必须与提交的规格完全相等。漂移用例覆盖新增列拒绝、`--refresh` 合并且保留删列、`--drop-columns` 后恢复生成、重复生成零写入。
- CLI：缺主键、未知类型（警告但写规格）、非法路由、未确认漂移拒绝生成与 `--force` 绕过，以及 v1.5 的硬错误（主子表组合导入、缺部门表单字段、非法 `batchField`、子表超过 3 张），全部通过 `openProjectFn` 注入夹具表，不需要数据库；硬错误在 `--force` 下同样拒绝且不渲染任何文件。
- 编译与类型检查：`bash hack/test-codegen.sh <mysql|postgres> --verify` 在干净检出里跑真实 CLI（`init` → `generate`，富表用提交的规格），再执行 `go build ./...` 与 `npm run typecheck`；结束时删除生成的演示文件。CI 的 `codegen` job 在双库 matrix 上跑这条命令。
- 端到端人工验收见 `docs/testing.md`。

## 限制

- 英语复数用朴素 `+s`；不规则路由在规格里写死。
- 未知 SQL 类型只警告，`validate` 会显式报出。
- 不支持组合主键或非 `id` 主键。
