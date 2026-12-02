# 06: 文档、golden 与双库验收

**What to build:** 把 v1.5 的产物与行为锁进 golden 和 CI，更新所有相关文档，并在 MySQL 8 与 PostgreSQL 17 各完成一次人工端到端验收。

**Blocked by:** 02、03、04、05.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] 新增主子表与树表 fixture 的全产物 golden；单表 fixture 扩展导入导出与批量的产物；模板改动显式失败。
- [ ] CLI 失败路径有测试：非法组合、缺部门字段、非法 `batchField`、超限、漂移未确认。
- [ ] CI 双库 matrix 跑反查、golden 与生成物编译；前端 `vue-tsc --noEmit` 通过。
- [ ] `docs/codegen.md`、`docs/api-conventions.md`、`docs/testing.md`、`docs/roadmap.md` 更新为 v1.5 实际行为。
- [ ] MySQL 与 PostgreSQL 各完成一次生成 → 迁移 → 种子 → 登录 → 主子表 / 树 / 导入导出 / 批量的端到端验收，并记入 `docs/testing.md`。
