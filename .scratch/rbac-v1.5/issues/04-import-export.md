# 04: 导入导出——xlsx、全有或全无与脱敏

**What to build:** 对 `import: true` / `export: true` 的规格生成模板下载、导入、导出端点与前端按钮；导入单事务全有或全无并返回逐行错误；导出应用筛选、数据权限与脱敏。

**Blocked by:** 01、03（树表导出）.

**Status:** resolved
**Category:** enhancement

- [x] `sheet` 包用 `excelize` 实现解析、生成与表头匹配：label 精确、顺序无关、未知列忽略、缺必需列报错。
- [x] 导入 ≤5,000 行且 ≤10 MB，超出返回 `VALIDATION_IMPORT_ROWS`；校验失败返回 422、`data.errors` 前 100 条 `{row,column,message}` 与 `totalErrors`，任一行失败整批不写。
- [x] 导入只插入不更新，唯一键冲突按行报错；字典接受 label 或 value，switch 接受 `1/0` 与 `启用/禁用`，日期接受 Excel 日期与 `YYYY-MM-DD HH:mm:ss`。
- [x] 导出 ≤10,000 行，超出返回 `VALIDATION_EXPORT_ROWS`；列取 `list: true`，字典 / 状态输出标签、时间格式化、敏感列遮蔽，应用筛选与数据权限，树表带原始 `parent_id`。
- [x] `import-template` 只含表头；无数据导出也生成表头文件。
- [x] 权限码 `:import` / `:export` 随种子幂等写入；导入、导出各写一条汇总审计。
- [x] `dataScope: dept` 模块的部门列按 id 或唯一名称导入并校验范围。
- [x] 前端提供模板下载、上传、逐行错误弹窗与按当前筛选导出。
- [x] golden、`sheet` 单测与集成测试（含回滚、超限、脱敏）通过。

## Answer

- 运行时（`app/admin/internal/service/sheet`）：
  - `Parse` 用 `excelize` 读首个工作表：表头按 label 精确匹配（去空白、首个出现优先），列顺序无关，未知列忽略，缺必需列记一条「缺少必需列」错误；数据行超过 `MaxImportRows`（5000）或文件超过 `MaxImportBytes`（10 MB）返回 `VALIDATION_IMPORT_ROWS`（422）。
  - 单元格按列类型转换：文本校验长度，整数 / 小数 / 布尔，switch 接受 `1/0`、`启用/禁用`、`是/否`，字典接受 label 或 value（数值字典返回数值），日期接受 `YYYY-MM-DD HH:mm:ss` 等文本形式与 Excel 日期序列号，部门列交给列自己的 `Resolve`。
  - `Result` 收集逐行问题：`ErrorPayload{Errors, TotalErrors}` 只报前 `MaxReportedErrors`（100）条；`ValidationError` 同时实现 `Code()`（`REQUEST_VALIDATION_FAILED`，422）与 `Data()`，响应中间件据此在信封里带上 `data.errors`。
  - `Write` / `Template` 生成 xlsx：表头加粗、冻结首行、列宽 18；字典与状态写标签、布尔写「是/否」、时间写 `2006-01-02 15:04:05`；`Template` 只写表头。
  - `ReadUploadFile` 按 `MaxImportBytes` 限量读取上传文件，避免把超大请求读进内存。
- 运行时配套（既有服务）：
  - `dept.ResolveByNameOrID` 按 id 或唯一名称解析部门，0 条返回 `RESOURCE_NOT_FOUND`，多条返回 `RESOURCE_CONFLICT`（部门名称不唯一）。
  - 响应中间件新增 `WriteFile`：写 `application/octet-stream` 与 `Content-Disposition`，并跳过 JSON 信封；错误信封支持携带 `data`。
  - 新增业务码 `VALIDATION_IMPORT_ROWS`（40005，422）、`VALIDATION_EXPORT_ROWS`（40006，422）。
- 渲染（`app/codegen/internal/render`）：
  - 新模板 `sheet.go.tmpl`（`ScaffoldOnce`）：`importColumns` / `exportColumns` 把模块字段映射到 `sheet.Column`（字典列带 `dictItems`，部门列带 `resolveDept`）；`Import` 解析后在一个事务里逐行插入，唯一键冲突记为该行的错误并回滚整批；`Export` 复用 `scopedModel`（同一套筛选与数据权限），超过 `sheet.MaxExportRows` 返回 `VALIDATION_EXPORT_ROWS`，敏感列按 `sensitive:view` 遮蔽，字典 / 状态写标签；导入与导出各写一条汇总审计（`<module>.import` / `<module>.export`）。
  - service 模板抽出 `scopedModel(ctx, query)`，`List`、`Tree` 与 `Export` 共用，导出看到的行与列表一致；datetime 表单字段先解析为 `*gtime.Time` 再写 DO。
  - api 模板新增 `ImportReq`（`mime:"multipart/form-data"` + `*ghttp.UploadFile`）、`ImportRes`、`ImportTemplateReq/Res`、`ExportReq/Res`；controller 模板新增 `Import` / `ImportTemplate` / `Export`，权限码为 `<module>:import` / `<module>:export`。
  - 种子动作在基础四码之外追加 `:import` / `:export`（`ensurePermission` 幂等写入）；树模块的导出额外带原始 `parent_id`。
  - 前端：client 增加 `importTemplate()` / `import(file)` / `exportData(params)`；视图增加导入、导出按钮与导入弹窗（模板下载、`el-upload`）、逐行错误弹窗（`el-table` + 总数提示）；新增 `web/src/utils/file.ts` 提供 `downloadBlob` 与 `fileTimestamp`。
- 测试与验证：
  - `sheet` 单测覆盖表头匹配、类型转换、行数与字节上限、错误截断与导出格式。
  - render 测试覆盖导入 / 导出产物、树模块导出带 `parent_id`；golden `testdata/golden/sheet/**` + `testdata/specs/sheet.yaml` 覆盖导入导出 fixture。
  - codegen 集成 `TestSheetPipelineMatchesGolden` 在 MySQL 8 / PostgreSQL 17 上校验活表并对比同一 golden。
  - admin 集成 `app/admin/integration/sheet_lifecycle_test.go`（11 个用例）覆盖：模板只含表头、表头乱序与未知列、字典 label / value、switch / 日期转换、逐行错误与整批不写、缺必需列、唯一键冲突回滚、超过 5000 行、部门按名称与 id 导入、部门越权被拒、无数据导出只含表头、导出筛选与数据权限与脱敏、超过 10000 行导出被拒。
  - `gofmt -l app` 无输出；`go vet ./...`、`go test ./...` 通过；`hack/test-integration.sh mysql|postgres` 全套通过（MySQL 8：109.3s，PostgreSQL 17：104.4s）；`hack/test-codegen.sh mysql --verify` 与 `hack/test-codegen.sh postgres` 通过（生成 demo / rich / aggregate / tree / contact 后 `go build ./...` 与 `vue-tsc --noEmit` 通过）；`npm run typecheck`、`npm run build` 与 `npm test`（67 个用例）通过。
