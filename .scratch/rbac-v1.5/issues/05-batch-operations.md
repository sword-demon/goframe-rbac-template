# 05: 批量操作——删除、更新与汇总审计

**What to build:** 对声明了 `batchField` 的规格生成批量删除与批量更新端点及前端工具栏；整批一个事务、上限 500、逐行复用单条规则，写一条汇总审计。

**Blocked by:** 01、03（树表批量删除规则）.

**Status:** resolved
**Category:** enhancement

- [x] `POST /<route>/batch-delete` 复用 `<module>:delete`；`POST /<route>/batch-update` 使用 `<module>:batch`，值只能来自 `batchField` 的可选值。
- [x] 单次超过 500 条返回 `VALIDATION_BATCH_SIZE`；整批一个事务，任一行失败全部回滚。
- [x] 树表中有子节点的行导致整批失败并返回 409。
- [x] 写一条 `<module>.batch_delete` / `.batch_update` 汇总审计，detail 含数量与最多 100 个 id，在事务提交后写。
- [x] 前端加 selection 列与工具栏按钮，按权限显隐；批量更新弹窗从字典取值。
- [x] golden、`batch` 单测与集成测试（回滚、超限、树表保护）通过。

## Answer

- 运行时（`app/admin/internal/service/batch`）：`Run` 校验 id 列表（空、`id <= 0` 返回 `REQUEST_VALIDATION_FAILED`，超过 `MaxRows`（500）返回 `VALIDATION_BATCH_SIZE`（40007，422）），按首次出现顺序去重，在一个事务里逐行调用 `Apply`，任一行失败整批回滚；仅在事务提交后写一条汇总审计，detail 为 `{count, ids}`，`ids` 只保留前 `MaxReportedIDs`（100）个。
- 新增业务码 `VALIDATION_BATCH_SIZE`（40007，422）。
- 渲染（`app/codegen/internal/render`）：
  - 新模板 `batch.go.tmpl`（`ScaffoldOnce`）：`batchScope` 按模块数据权限收窄，范围外的行与不存在的行一样返回 `RESOURCE_NOT_FOUND`；`BatchDelete` 复用单条删除规则，树模块先查 `tree.HasChildren`，有子节点返回 `RBAC_TREE_HAS_CHILDREN`（409）；`BatchUpdate` 只写 `batchField` 一列，switch 走 `refdata.ValidateStatus`，字典走 `container.Dict.Lookup` 校验可选值。
  - api 模板新增 `BatchDeleteReq/Res`、`BatchUpdateReq/Res`；controller 模板 `BatchDelete` 校验 `<module>:delete`，`BatchUpdate` 校验 `<module>:batch`；种子追加 `<module>:batch` 权限。
  - 前端：client 增加 `batchDelete` / `batchUpdate`；视图加 selection 列与「批量删除」「批量更新」按钮（按 `:delete` / `:batch` 显隐，未选中时禁用），批量更新弹窗字典字段取 `dictOptions`，switch 字段取启用 / 禁用。
  - 去掉 `ensureCapabilitiesRendered`：批量是最后一个未实现的 v1.5 能力。
- 测试与验证：
  - `batch` 单测覆盖空列表、非法 id、超限、去重保序、正好 500 条、缺少 `Apply`。
  - 集成测试 `TestBatchLifecycle`（自建 `it_batch_item`，不落生成文件）覆盖非法值、缺行回滚、去重计数、汇总审计、树表 409、超限、软删除、审计 id 截断；MySQL 8 与 PostgreSQL 17 都通过。
  - golden `testdata/golden/sheet/**` 与 `testdata/specs/sheet.yaml` 增加 `batchField: status`；`hack/test-codegen.sh mysql --verify` 与 `postgres` 通过。
  - `batch` 包合并覆盖率 100%，基线由 `batch/=0` 提升到 `batch/=99`。
