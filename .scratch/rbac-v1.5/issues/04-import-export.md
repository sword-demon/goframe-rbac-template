# 04: 导入导出——xlsx、全有或全无与脱敏

**What to build:** 对 `import: true` / `export: true` 的规格生成模板下载、导入、导出端点与前端按钮；导入单事务全有或全无并返回逐行错误；导出应用筛选、数据权限与脱敏。

**Blocked by:** 01、03（树表导出）.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] `sheet` 包用 `excelize` 实现解析、生成与表头匹配：label 精确、顺序无关、未知列忽略、缺必需列报错。
- [ ] 导入 ≤5,000 行且 ≤10 MB，超出返回 `VALIDATION_IMPORT_ROWS`；校验失败返回 422、`data.errors` 前 100 条 `{row,column,message}` 与 `totalErrors`，任一行失败整批不写。
- [ ] 导入只插入不更新，唯一键冲突按行报错；字典接受 label 或 value，switch 接受 `1/0` 与 `启用/禁用`，日期接受 Excel 日期与 `YYYY-MM-DD HH:mm:ss`。
- [ ] 导出 ≤10,000 行，超出返回 `VALIDATION_EXPORT_ROWS`；列取 `list: true`，字典 / 状态输出标签、时间格式化、敏感列遮蔽，应用筛选与数据权限，树表带原始 `parent_id`。
- [ ] `import-template` 只含表头；无数据导出也生成表头文件。
- [ ] 权限码 `:import` / `:export` 随种子幂等写入；导入、导出各写一条汇总审计。
- [ ] `dataScope: dept` 模块的部门列按 id 或唯一名称导入并校验范围。
- [ ] 前端提供模板下载、上传、逐行错误弹窗与按当前筛选导出。
- [ ] golden、`sheet` 单测与集成测试（含回滚、超限、脱敏）通过。
