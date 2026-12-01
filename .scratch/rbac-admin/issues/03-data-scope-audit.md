# 03: 行级数据权限与审计归属验收

**What to build:** 验证 `ALL`、`SELF`、`DEPT`、`DEPT_AND_CHILDREN`、`CUSTOM_DEPTS` 五种数据权限，以及多角色、多部门并集；验证部门移动后的下级范围，以及审计日志按事件时部门快照过滤。

**Blocked by:** 01: Integration Harness 与认证验收.

**Status:** resolved
**Category:** enhancement

- [x] 五种数据权限分别返回预期用户与审计日志。
- [x] 多角色、多部门取并集，不出现拒绝优先。
- [x] 部门移动后，`DEPT_AND_CHILDREN` 反映新层级。
- [x] 用户调岗后，历史审计日志仍归属事件发生时部门。
- [x] 越权用户/日志查询返回空结果，而不是泄露数据。

## Answer

- 新增 `app/admin/integration/datascope_test.go`：通过真实 HTTP、MySQL 和 Casbin 覆盖 `ALL`、`SELF`、`DEPT`、`DEPT_AND_CHILDREN`、`CUSTOM_DEPTS` 的用户列表与审计日志。
- 覆盖多角色、多部门并集、子树部门移动后的层级变化、用户调岗后的历史/新审计快照，以及越权查询返回空结果。
- 修复 `scope.Resolve/Apply` 的并集语义：`SELF` 与 `DEPT/CUSTOM_DEPTS` 组合时保留本人记录；无部门的有范围角色返回空集合，而不是退化为 `SELF`；默认资源也支持 `IncludeSelf`。
- 用户/审计部门过滤改为子查询，避免把大量日志/用户 ID 读入内存后拼接大 `IN`；资源名使用 `Resource` 类型，移除魔法字符串。
- 创建接口统一返回 201，响应中间件保留显式 2xx 状态，测试 helper 只接受 201。
- 移动测试加入孙部门，并直接 SQL 校验 `sys_audit_log_dept` 未被改写；补充 `CUSTOM_DEPTS`/`DEPT_AND_CHILDREN` 空范围用例。
- 验证：数据权限集成测试通过，覆盖五种范围、多角色/多部门并集、无部门有范围角色的空结果、子树移动、调岗后的新旧审计快照与越权空结果；`go test ./...`、含集成标签的 `go vet ./...`、`go build ./...` 通过。
