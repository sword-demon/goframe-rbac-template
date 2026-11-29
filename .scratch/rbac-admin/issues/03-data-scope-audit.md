# 03: 行级数据权限与审计归属验收

**What to build:** 验证 `ALL`、`SELF`、`DEPT`、`DEPT_AND_CHILDREN`、`CUSTOM_DEPTS` 五种数据权限，以及多角色、多部门并集；验证部门移动后的下级范围，以及审计日志按事件时部门快照过滤。

**Blocked by:** 01: Integration Harness 与认证验收.

**Status:** ready-for-agent

- [ ] 五种数据权限分别返回预期用户与审计日志。
- [ ] 多角色、多部门取并集，不出现拒绝优先。
- [ ] 部门移动后，`DEPT_AND_CHILDREN` 反映新层级。
- [ ] 用户调岗后，历史审计日志仍归属事件发生时部门。
- [ ] 越权用户/日志查询返回空结果，而不是泄露数据。
