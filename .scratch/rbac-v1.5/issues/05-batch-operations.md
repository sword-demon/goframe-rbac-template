# 05: 批量操作——删除、更新与汇总审计

**What to build:** 对声明了 `batchField` 的规格生成批量删除与批量更新端点及前端工具栏；整批一个事务、上限 500、逐行复用单条规则，写一条汇总审计。

**Blocked by:** 01、03（树表批量删除规则）.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] `POST /<route>/batch-delete` 复用 `<module>:delete`；`POST /<route>/batch-update` 使用 `<module>:batch`，值只能来自 `batchField` 的可选值。
- [ ] 单次超过 500 条返回 `VALIDATION_BATCH_SIZE`；整批一个事务，任一行失败全部回滚。
- [ ] 树表中有子节点的行导致整批失败并返回 409。
- [ ] 写一条 `<module>.batch_delete` / `.batch_update` 汇总审计，detail 含数量与最多 100 个 id，在事务提交后写。
- [ ] 前端加 selection 列与工具栏按钮，按权限显隐；批量更新弹窗从字典取值。
- [ ] golden、`batch` 单测与集成测试（回滚、超限、树表保护）通过。
