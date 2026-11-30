# 行级数据权限采用角色范围并集

数据权限挂在角色上，支持 `ALL`、`SELF`、`DEPT`、`DEPT_AND_CHILDREN`、`CUSTOM_DEPTS`。用户属于多个部门时，`DEPT` 取全部所属部门，`DEPT_AND_CHILDREN` 取所有所属部门及各自下级；多角色取并集，不做拒绝优先。查询层统一注入 `DataScope` 过滤，实体通过 `dept_id`/`created_by` 显式接入；v1 覆盖用户列表与审计日志。代价是没有拒绝规则、过滤必须一致落地；收益是语义简单，与多角色、多部门模型一致。

## 边界语义

- `ALL` 是单调放宽：任一角色为 `ALL` 即整体为 `ALL`，其余范围不再计算。
- `SELF` 与部门范围并存时取并集，即“本人 + 部门内数据”，而不是二选一。
- 用户没有任何部门时，`DEPT`/`DEPT_AND_CHILDREN` 贡献空集合；角色使用 `CUSTOM_DEPTS` 但未配置部门时同样贡献空集合。若用户没有任何 `SELF` 授权，整体结果为空，等价于看不到任何行，不会退化为 `SELF`。
- 没有任何有效角色授予范围时默认拒绝，返回空集合而不是全量。
- 停用角色（`status != 1`）不参与范围计算；内置 `super_admin` 角色除外，始终按 `ALL` 处理。

范围并集由 `internal/service/scope.unionRoleGrants` 纯函数实现，只负责 `SELF` 与部门集合的合并，可脱离数据库单测；`Resolve` 负责读取角色、部门与自定义部门，把生效角色转换为 `roleGrant`，并在遇到 `ALL` 时直接短路返回。
