# RBAC Admin v1.4 规格：代码生成器

Status: resolved
Category: enhancement

## Problem Statement

`docs/idea.md` 把「集成代码生成器」列为模板卖点，但仓库里还没有实现：

- 新增一个模块要手写 14 处：模块自有的 API、controller、service、前端视图；共享的 `cmd.go`、`container.go`、`seed.go`、`scope.go`、`rbac.ts`、`types.ts`、`catalog.ts`；以及 `gf gen dao` 的四件套。
- 漏路由、漏菜单、漏权限码是常态；同类模块在权限码写法、字典绑定、脱敏接入上各写各的。
- `app/svc-template` 只是 `gf init` 的脚手架，`gf gen` 只到 DAO/骨架，不产出 CRUD 垂直切片和前端页面。

结果是模板能演示「有代码生成器」，但不能让二次开发者少写一个模块。

## Solution

- 新增 `app/codegen` 开发期 CLI（`init` / `generate` / `validate`），不进任何镜像，不挂 admin API（ADR-0024）。
- 输入是**已存在的表**与一份提交进仓库的**模块规格**：表提供物理结构，规格提供界面语义（ADR-0026）。生成器不生成建表 DDL。
- 输出单表 CRUD 的完整垂直切片：Go 的 api / controller / service、路由注册、菜单与权限种子；Vue 的视图、API client 与类型。DAO 四件套交给 `gf gen dao`。
- v1.4 一次性改造出扩展点：路由注册包、seed 追加列表、`scope` 收集点、前端 `import.meta.glob`；此后生成新模块只写新文件（ADR-0025）。
- 脱敏按规格字段生成；数据权限与 CRUD 审计都是显式开关。

## User Stories

1. As a 二次开发者, I want 对着已有表生成完整 CRUD 模块, so that 不用手抄 14 处。
2. As a 二次开发者, I want 生成结果与手写模块同构, so that 后续维护没有两套风格。
3. As a 二次开发者, I want 一份可 review 的模块规格, so that 生成什么在提交里看得见。
4. As a 二次开发者, I want 加字段后能合并规格并重生成, so that 表演进不会让规格悄悄过期。
5. As a 二次开发者, I want 生成器只写新文件和注册文件, so that 手写代码不会被重生成吞掉。
6. As a 二次开发者, I want 模板可覆盖, so that 团队能固化自己的风格。
7. As a 管理员, I want 新模块的菜单与权限随种子幂等出现, so that 不用手工补权限。
8. As a 安全负责人, I want 生成模块默认受权限码保护, so that 新接口不会裸奔。
9. As a 安全负责人, I want 敏感字段默认脱敏、明文查看留审计, so that 生成代码不绕开既有安全模型。
10. As a 安全负责人, I want 数据权限与审计必须显式开启, so that 不是每个业务表都被塞进授权/审计。
11. As a 运维, I want 生成器不进生产镜像, so that 运行时没有生成能力。
12. As a 兼容性负责人, I want MySQL 与 PostgreSQL 同样支持, so that 换库不影响生成。
13. As a 审计员, I want 开启审计的生成模块记录 create/update/delete, so that 变更可追溯。
14. As a 前端开发者, I want 生成的视图自动接入动态路由, so that 不用改集中路由表。

## Implementation Decisions

1. **形态**：`app/codegen` 独立二进制，命令 `init`（交互生成规格）、`generate`（产出代码，支持 `--dry-run` / `--force`）、`validate`（校验规格与漂移）。从仓库根运行，向上找 `go.mod` 定位 root；DSN 取 `DATABASE_DSN`，否则读 `app/admin/manifest/config/config.yaml`，**不读** `app/admin/hack/config.yaml`（那是 gf 脚手架的开发链接，可能指向另一套库）。不进任何镜像，不挂 admin API（ADR-0024）。
2. **输入**：反向工程已存在的表，MySQL 8 与 PostgreSQL 17 同级；不生成建表 DDL，迁移仍由开发者手写并先应用。`generate` 发现 `app/admin/internal/dao/<table>.go` 缺失时调用 `gf gen dao`（`gf` 不可用则报错并给出命令），已存在则跳过。
3. **模块规格**：`app/admin/manifest/codegen/<module>.yaml`，首行 `version: 1`，提交进仓库；它描述路由、菜单、权限码、字段界面语义、审计与数据权限，是生成与重生成的事实源（ADR-0026）。`init` 的推断规则：每列一个提示、默认值来自约定、`--yes` 全接受；未知 SQL 类型 → 文本控件 + 警告；没有 `id` 主键 → 报错退出；`created_at` / `updated_at` / `deleted_at` 自动隐藏；列注释作为标签，缺省用列名；字典 code 必须手填。
4. **规格漂移**：`validate` 比较规格与活表，报告新增/删除列；`init --refresh` 合并新列并给默认语义，保留用户已设字段，不自动删列，删列需显式确认；`generate` 先跑校验，遇到未确认的漂移就拒绝生成，`--force` 才继续。
5. **产物**：Go 的 api 载荷、controller、service、路由注册、菜单与权限种子；Vue 的视图、API client 与类型；DAO/DO/entity 交给 `gf gen dao`。不生成测试，不生成建表迁移，不生成 admin 生成页面。
6. **命名映射**（规格可逐项覆盖）：

   | 产物 | `sys_notice_type` 的值 | 规则 |
   | --- | --- | --- |
   | 模块码 / 规格文件名 | `notice_type` | 去 `sys_` 前缀，保留下划线 |
   | 权限码 | `notice_type:list` / `:create` / `:update` / `:delete` | 与现有 `job:list` 同风格 |
   | Go 包与目录 | `noticetype` | 去下划线 |
   | API 路径 | `/notice-types` | 下划线→连字符，朴素复数，规格可写死 |
   | 前端视图 | `views/system/notice-type/index.vue` | 菜单 `component` = `system/notice-type/index` |
   | 菜单父节点 | `menu:system`（默认） | 排序缺省追加到末尾 |

7. **扩展点**（ADR-0025）：
   - 路由：生成文件放 `app/admin/internal/controller/generated/`，通过 `init` 收集；`cmd.go` 一次性加一行 `generated.Bind(group)`。生成模块是叶子模块，controller 的 `NewV1()` 自行构造 service，不改 `container.go`。
   - 种子：生成文件放 `app/admin/internal/boot/generated_<module>.go`（package `boot`），通过 `init` 追加到一次性声明的 `generatedSeeders`；`seed.go` 在既有事务内遍历执行。
   - 数据权限：仅在规格声明 `dataScope: dept` 时生成 `app/admin/internal/service/scope/generated_<module>.go`（package `scope`），经一次性收集点登记描述符。
   - 前端：`catalog.ts` / `dynamic.ts` 改为 `import.meta.glob` 解析组件，旧 catalog 保留为兜底；生成的 API client 放 `web/src/api/generated/<module>.ts`，视图直接 import。
8. **覆盖策略**：分两类。「脚手架一次」——api、controller、service、视图，存在即跳过，`--force` 才覆盖；「生成器拥有」——路由注册、seed、scope、前端 client，每次重生成。分类写在模板元数据里，不靠文件名猜。
9. **模板**：Go `text/template` + `go:embed`；每个产物一个命名模板，代码里维护「模板名 → 输出路径」映射；`app/codegen/overrides/` 放同名文件即覆盖。模板清单：`api.go.tmpl`、`controller.go.tmpl`、`service.go.tmpl`、`view.vue.tmpl`、`client.ts.tmpl`、`registry.go.tmpl`、`seed.go.tmpl`、`scope.go.tmpl`。
10. **脱敏**：规格字段声明 `mask: phone|email|id_card|bank_card|address` 时，service 调用 `internal/service/mask`；默认遮蔽，`sensitive:view` 权限才返回明文并写审计。
11. **数据权限**：默认不生成；规格声明 `dataScope: dept` 时登记 `scope` 资源描述符，按既有 `DEPT` / `DEPT_AND_CHILDREN` 语义过滤。
12. **审计**：默认不写；规格声明 `audit: true` 时对 create / update / delete 写审计，动作名 `<module>.<create|update|delete>`。脱敏明文查看不受该开关影响，始终写审计。
13. **查询与校验**：查询算子写在规格里——默认 `eq`，名称/编码用 `like`，时间用 `between`；只有 `query: true` 的字段渲染筛选。前端校验从表结构推导（NOT NULL → 必填，VARCHAR 长度 → maxLength），规格可覆盖；后端 API tag 同源生成。
14. **约定**：沿用 admin 手写单文件 controller/service 风格，不用 `gf gen ctrl` 的 `_new.go` 布局；权限码保持字符串字面量；软删除与时间字段交给 ORM；唯一键冲突走 `dberr` 映射为 `CodeConflict`；分页用 `PageResult`；字典下拉用 `web/src/packages/dictionary`；表有 `deleted_at` 走软删除，没有就硬删除。
15. **菜单与权限种子**：一个菜单 + 四个按钮权限；父节点与排序来自规格，缺省挂 `menu:system` 且追加到末尾；沿用 `ensurePermission` 的读后写幂等；不生成角色绑定，Casbin 的 `*` 策略继续覆盖超级管理员。
16. **生成后验证**：自动跑 `gofmt` 与 `go build ./app/admin/...`；前端只打印 `npm run check` 提示，不代跑。
17. **方言**：反查分别走 `information_schema` 与 `pg_catalog`；类型 → 控件映射同一套测试体按 `TEST_DATABASE_DSN` scheme 跑两遍，不为方言 fork。
18. **文档**：新增 `docs/codegen.md`；`GLOSSARY.md` 已有「代码生成器 / 模块规格 / 生成模块」；决策记录为 ADR-0024 / 0025 / 0026。

## Testing Decisions

- **单元**：规格加载与校验、`init` 默认推断、类型 → 控件映射、命名映射、漂移 diff、模板覆盖优先级。
- **golden**：两个 fixture 的全部产物——最小表 `sys_demo`（id/name/status/sort/remark/时间戳/软删）与富表 `sys_notice_type`（字典、脱敏、`dataScope: dept`、`audit: true`、多词命名、自定义 route）。
- **反查**：同一套测试体在 MySQL 8 与 PostgreSQL 17 上各跑一次，按 `TEST_DATABASE_DSN` 选驱动。
- **CLI**：`init --yes`、`generate --dry-run`、`--force`、重复生成幂等、`overrides/` 同名覆盖、`validate` 失败路径（缺 `id` 主键、未知类型、非法路由）。
- **编译冒烟**：生成到临时目录后 `gofmt -l` 为空、`go build ./...` 通过。
- **admin 集成**：以 fixture 生成的模块注册进现有路由，验证四个权限码的 403 矩阵、seed 幂等、菜单出现；生成视图通过 `vue-tsc --noEmit`。
- **端到端**：一次人工验收（生成 → 迁移 → seed → 登录 → CRUD）记录进 `docs/testing.md`。

## 验收口径

1. 在带 `sys_demo` 的库上执行 `init --table sys_demo` 得到规格，`generate --module demo` 产出模块；`gofmt -l` 为空，`go build ./...` 与 `npm run check` 通过。
2. 同一流程在 MySQL 8 与 PostgreSQL 17 上均成功；反查使用同一套测试体。
3. 第二次 `generate` 是 no-op；`--force` 只覆盖「生成器拥有」的文件，手改过的 service/视图不被吞。
4. seed 重跑幂等；生成模块的菜单与四个权限码可见，重复 seed 不产生重复行。
5. 无权限账号调用 list/create/update/delete 全部 403；有权限账号通过。
6. 脱敏字段默认遮蔽；带 `sensitive:view` 返回明文且审计表新增一条查看记录。
7. 规格声明 `dataScope: dept` 时列表按部门过滤；`audit: true` 时 create/update/delete 各写一条审计。
8. 给表新增一列后 `validate` 报告漂移且 `generate` 拒绝；`init --refresh` 合并新列并保留用户设置；删除列需显式确认。
9. `overrides/` 放入同名模板后输出改变；`validate` 对缺 `id` 主键、未知类型、非法路由分别报错。
10. 富表 fixture 的字典下拉、查询算子、前端校验规则符合规格声明。
11. 端到端人工验收记录写入 `docs/testing.md`。

## Out of Scope

- 主子表、树表、导入导出、文件上传、批量操作
- admin 内的代码生成页面（运行期生成）
- 建表 DDL 或迁移生成
- 为生成模块生成测试
- `app/job` 或其他 app 的模块生成
- 多租户感知
- 英语复数库（朴素 `+s`，不规则路由由规格写死）

## Further Notes

- **为什么不用区域标记**：生成器要落地的共享文件有 7 处；区域标记让每次生成都写这些文件，手改会被吞掉，多分支还会在同一区间冲突。扩展点的一次性改造换来「生成新模块只写新文件」（ADR-0025）。
- **为什么规格独立于表**：哪些列进列表、哪个绑字典、要不要脱敏与数据权限，SQL 里没有；把这些塞进表注释不可 review、不可版本化，从列名猜则会在字典和查询算子上生成看似合理但错误的结果（ADR-0026）。
- **为什么不做运行期页面**：生成结果是源码，要进仓库、过 `go build` 与 `vue-tsc`，在运行中的容器里无法闭环；生成器因此不进镜像（ADR-0024）。
- **未知类型**：只警告、不猜测；`validate` 会把这个风险显式报出来。
- **扩展点风险**：路由、seed、scope、前端 glob 的一次性改造触碰现有组装，由现有集成测试兜底；旧 catalog 必须保留为兜底，否则存量菜单会掉。

## Comments

### Grilling Note — 2026-12-01

设计在本次会话中逐轮收敛，19 个决策均已确认；frontier 为空。实现票 01–06 已创建于 `issues/`：01 预改造，02 最小端到端，03 富表语义，04 重生成与漂移，05 PostgreSQL，06 golden 与验收。领域词已写入 `GLOSSARY.md`，决策记录为 ADR-0024 / 0025 / 0026。
