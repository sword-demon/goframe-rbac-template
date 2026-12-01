# 06: golden、CI 与端到端验收

**What to build:** 生成器的输出与行为被测试锁住：两个 fixture 的全产物 golden、CLI 失败路径、重复生成幂等、覆盖优先级；生成输出在 CI 中完成编译与前端类型检查；一次人工端到端验收记录进测试文档。

**Blocked by:** 03、04、05.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] 最小表与富表两个 fixture 的全部产物 golden 覆盖，模板改动会显式失败。
- [ ] CLI 失败路径（缺主键、未知类型、非法路由、漂移未确认）都有测试。
- [ ] CI 在 MySQL/PostgreSQL 双库 matrix 上跑反查与 golden，并验证生成输出可编译、前端可类型检查。
- [ ] 端到端验收（生成 → 迁移 → seed → 登录 → CRUD → 脱敏/审计/数据权限）在 `docs/testing.md` 有可复现记录。
- [ ] `docs/codegen.md` 与实现一致，不再标注「设计待落地」。
