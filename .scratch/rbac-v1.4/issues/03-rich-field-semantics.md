# 03: 富表语义——字典、查询、校验、脱敏、审计与数据权限

**What to build:** 富表规格能声明字典字段、查询算子、校验覆盖、脱敏字段、CRUD 审计与部门数据权限；生成模块按声明工作：下拉有值、筛选按算子、必填与长度在前端和后端一致、脱敏默认遮蔽、明文查看写审计、开启的审计与数据权限生效。

**Blocked by:** 02.

**Status:** resolved
**Category:** enhancement

- [x] 字典字段的列表标签与表单下拉来自对应字典，空字典不伪造选项。
- [x] 名称/编码的 `like`、时间的 `between`、默认 `eq` 在列表筛选中生效；未声明查询的字段不出现筛选。
- [x] NOT NULL 与长度约束在前后端都生成校验；规格覆盖优先。
- [x] 脱敏字段默认遮蔽；带 `sensitive:view` 返回明文且审计表新增一条查看记录。
- [x] `audit: true` 时 create/update/delete 各写一条审计；`dataScope: dept` 时列表按部门过滤。
- [x] 默认未声明的模块不写 CRUD 审计、不登记数据权限。

## Answer

- 规格与校验（`app/codegen/internal/spec`）：
  - `Spec` 新增 `dataScope`（`""`/`dept`）、`audit`；`Field` 新增 `dict`、`mask`。
  - `control: select` 与 `dict` 必须成对；`dict` 代码不得带首尾空白；`mask` 只能是 `phone`/`email`/`id_card`/`bank_card`/`address` 且只用于字符串列；`between` 只用于时间列；`dataScope: dept` 要求活表存在 `dept_id`。
  - 规格里的 `required` / `maxLength` 覆盖表推导值，同一组值同时驱动后端 `v:` tag 与前端表单规则。
- 渲染（`app/codegen/internal/render`）：
  - service 按算子生成筛选：`like` 去空白 `%kw%`；`eq` 参数为指针；`between` 用 `WhereGTE`/`WhereLTE`，API 参数为 `<json>Start`/`<json>End` 字符串，controller 用 `internal/query.Time` 解析。
  - 字典字段在视图里通过 `packages/dictionary` 拉取选项，列表渲染标签，表单与筛选使用字典值；空字典只是空列表。
  - 脱敏字段：列表默认走 `mask.<Func>`；`authz.Can(ctx, "sensitive:view")` 为真时返回明文并写 `<module>.sensitive.view` 审计（`scope`/`count`）。
  - 脱敏编辑安全：表单不回填脱敏值，占位“留空保持不变”；service Update 只在该字段非空时赋值，其余字段照常写入（DO 未设字段自动忽略）。
  - `audit: true`：create/update/delete 各写一条 `<module>.create|update|delete`。
  - `dataScope: dept`：列表先套 `container.Scope.Apply(ctx, model, scope.Resource("<module>"))`；额外产出 `internal/service/scope/generated_<module>.go`，以表自身 `dept_id` 过滤，有 `created_by` 时支持 SELF 并集。
  - 未声明的模块：不 import `container`/`scope`，不产 scope 文件（渲染测试断言）。
- 共享扩展（`app/admin/internal/service/scope`）：`resourceScope` 增加 `directDeptColumn`，`applyDeptScope` 支持表内直接部门列；SELF 在无 `selfColumn` 时返回 `1=0`；直接部门模式正确拼接部门占位参数。
- 人工端到端验收（MySQL 8，2026-12-01）：
  - 建 `sys_notice_type`（含 `dept_id`、`created_by`），`init` 后手改规格为 `dataScope: dept`、`audit: true`、`mask: phone`、`dict: notice_level`、`query: between`；`generate` 写 7 个文件并生成 DAO，`go build ./app/admin/...` 通过，`npm run check`（vue-tsc + dependency-cruiser）通过。
  - seed 写入菜单与四个权限码（5 行）。
  - `/api/v1/dicts/notice_level` 返回 `普通/normal`、`重要/important`。
  - 仅 `DEPT` 范围的 viewer 在 HQ 只看到 1 行（年度通知），手机号 `138****5678`，敏感查看审计 0 行。
  - 授予 `sensitive:view` 后手机号明文，审计表恰 1 行 `notice_type.sensitive.view`。
  - viewer 完成新增/编辑/删除，各写 1 行 `notice_type.create/update/delete`。
  - `publishedAtStart/End` 范围与 `name`+`level`+`status` 组合筛选各返回 1 行。
  - 空名称与 40 字符手机号返回 HTTP 422 `REQUEST_VALIDATION_FAILED`。
  - 菜单 `/system/notice-type` 映射 `system/notice-type/index`。
- 自动化验证：`gofmt -l app` 无输出；`go build ./...`、`go vet ./...`、`go test ./...` 通过；MySQL 集成套件通过；前端 `npm run check` 与 `npm test` 通过。渲染测试覆盖富表 7 文件、scope 描述符、脱敏/审计/范围/字典/between 关键字，以及最小模块默认关闭。
- 验收后删除临时 `notice_type` 规格、生成代码、DAO/DO/entity 与临时库；`git status` 无临时产物。
- 留给后续票：golden fixture/CI 与把人工验收写进 `docs/testing.md`（票 06）；PostgreSQL 反查（票 05）；`init --refresh`/漂移（票 04）。
