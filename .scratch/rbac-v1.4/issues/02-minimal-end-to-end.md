# 02: 最小表端到端——从表到可用的 CRUD 模块

**What to build:** 在 MySQL 上对一个最小表执行生成器：规格从表推断并可 review，生成结果直接是一个能编译、菜单可见、四个权限码受控、列表/表单/删除可用的模块（Go + Vue + 菜单与权限种子）。这是 v1.4 的 tracer bullet，后续票都在它上面生长。

**Blocked by:** 01.

**Status:** resolved
**Category:** enhancement

- [x] 在已建表并应用迁移的 MySQL 库上，生成器能产出规格；规格包含路由、菜单、权限码与字段界面语义。
- [x] 生成器产出可编译的 Go 与 Vue 代码，`gofmt` 无输出、`go build ./...`、`vue-tsc --noEmit` 通过。
- [x] 种子写入一个菜单与四个权限码；重复执行不产生重复行。
- [x] 无权限账号调用 list/create/update/delete 全部 403；有权限账号通过。
- [x] 登录后能经菜单进入页面，完成一次新增、编辑、删除与列表查询。
- [x] 生成过程不修改手工模块，不生成建表迁移或测试。

## Answer

- 新增开发期 CLI `app/codegen`：`init` / `generate` / `validate`（`main.go` + `internal/cli`）。核心分层保持纯函数：`schema`（方言中立的表形状）、`spec`（命名/推断/校验/YAML）、`render`（`go:embed` 模板）、`introspect`（MySQL `information_schema`）、`generate`（写文件、`gf gen dao`、`go build` 编排）、`database`（DSN 与连接）。
- `init` 反查活表后写 `app/admin/manifest/codegen/<module>.yaml`：路由、菜单、四个权限码、字段控件/必填/maxLength/list/form/query 均可 review。隐藏 `id`/`created_at`/`updated_at`/`deleted_at`；未知类型只警告。
- `generate` 产出 6 个文件：api、controller（`internal/controller/generated/`）、service、seed、前端 client、视图；DAO 四件套交给 `gf gen dao`。覆盖策略按文件归属：脚手架一次 vs 生成器拥有，支持 `--force` / `--dry-run`。
- 表结构细节：
  - DSN 缺 `charset` 时自动补 `utf8mb4`，否则中文列注释会以 latin1 读出（`database.withCharset`）。
  - 有数据库默认值的列不再推断为必填；默认值写进请求 tag（`d:"…"`）和前端表单初值，省略字段创建时落到表默认值。
  - 可为空的业务列被 `spec.Validate` 拒绝：`gf gen dao` 会生成指针字段，当前模板没有指针分支。
  - `JSON`/`JSONB` 映射为 textarea。
- 人工端到端验收（MySQL 8，2026-12-01）：
  - 用 `goframe_rbac` 的表结构复制出临时库 `goframe_codegen_accept`，建 `sys_demo` 后执行 `init --table sys_demo --module demo` 与 `generate --module demo`；`gf gen dao` 生成四件套，`go build ./app/admin/...` 通过。
  - seed 连跑两次：`menu:system:demo` 与 `demo:list/create/update/delete` 仍各 1 行。
  - 管理员 `/api/v1/menus/routes` 返回 `{path:/system/demo, component:system/demo/index, name:示例, sort:12}`。
  - 无角色账号：list/create/update/delete 全部 `403 RBAC_PERMISSION_DENIED`。
  - 授予 `menu:system:demo` + 四个动作后：菜单可见；新增（只传 `name`）返回 id，列表读到 `status=1`（默认值生效）；编辑后读到新值与 `status=0`；删除后列表 total 为 0。
- 验收后删除临时 `demo` 规格、生成代码、`sys_demo` DAO/DO/entity 与临时库；`git status` 只剩本票的生成器与 01 的 fixture。唯一的手工模块改动是把 `PageResult` 提到 `web/src/api/types.ts`，供现有与生成的 client 共用（一次性；生成器本身只写新文件）。生成器不写迁移、不写测试。
- 自动化验证：`gofmt -l app` 无输出；`go build ./...`、`go vet ./...`、`go test ./...` 通过；MySQL 集成套件 `ok ... 75.001s`；`npm run check` 通过，`npm test` 14 文件 / 65 用例通过；新增反查集成测试（`//go:build integration`，`TEST_DATABASE_DSN`）在 MySQL 上 PASS。
- 留给后续票：golden fixture/CI 与把本次人工验收写进 `docs/testing.md`（票 06）；PostgreSQL 反查（票 05）；`init --refresh`/漂移（票 04）；字典、脱敏、`dataScope`、`audit`（票 03）。
