# 06: 文档、golden 与双库验收

**What to build:** 把 v1.5 的产物与行为锁进 golden 和 CI，更新所有相关文档，并在 MySQL 8 与 PostgreSQL 17 各完成一次人工端到端验收。

**Blocked by:** 02、03、04、05.

**Status:** resolved
**Category:** enhancement

- [x] 新增主子表与树表 fixture 的全产物 golden；单表 fixture 扩展导入导出与批量的产物；模板改动显式失败。
- [x] CLI 失败路径有测试：非法组合、缺部门字段、非法 `batchField`、超限、漂移未确认。
- [x] CI 双库 matrix 跑反查、golden 与生成物编译；前端 `vue-tsc --noEmit` 通过。
- [x] `docs/codegen.md`、`docs/api-conventions.md`、`docs/testing.md`、`docs/roadmap.md` 更新为 v1.5 实际行为。
- [x] MySQL 与 PostgreSQL 各完成一次生成 → 迁移 → 种子 → 登录 → 主子表 / 树 / 导入导出 / 批量的端到端验收，并记入 `docs/testing.md`。

## Answer

前四项在 02–05 落地时已经满足，本票只补了缺的 CLI 失败路径与文档。`TestValidateRejectsCapabilityFailures` 通过注入的 `introspect.Loader` 驱动真实 CLI，覆盖主子表组合导入、缺部门表单字段、非法 `batchField`、子表超过 3 张，四处都返回 1 且不渲染文件，缺部门字段在 `--force` 下同样拒绝。

PostgreSQL 17 的人工走查用提交的 `aggregate.yaml`、`tree.yaml`、`sheet.yaml` 生成三个模块，经过迁移、种子、登录后逐项通过：主子表 diff 把旧条款软删、新条款留下、附件清空；树的成环返回 `VALIDATION_TREE_CYCLE`、删有子节点的根返回 `RBAC_TREE_HAS_CHILDREN`；坏行导入返回 `REQUEST_VALIDATION_FAILED` 且不落库，两行导入成功；管理员导出电话为明文、无 `sensitive:view` 的用户导出为掩码；批量更新与删除各影响 2 行并只写一条 `contact.batch_update` 审计。

MySQL 8 已于 2026-12-06 补跑同一走查并通过。`mysql:8.0`（8.0.41）容器建库建 fixture 表后，三个模块生成、7 个迁移、种子与 `:8015` 真实服务均成功；主子表 diff 与级联删除、树防环与删除保护、导入失败回滚与成功、导出脱敏、批量更新删除与汇总审计的观察结果与 PostgreSQL 一致。走查前额外建了 `contact_level` 字典（重要=`high`、普通=`normal`），其余步骤不变。证据已记入 `docs/testing.md`。
