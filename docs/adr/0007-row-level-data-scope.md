# 行级数据权限采用角色范围并集

数据权限挂在角色上，支持 `ALL`、`SELF`、`DEPT`、`DEPT_AND_CHILDREN`、`CUSTOM_DEPTS`。用户属于多个部门时，`DEPT` 取全部所属部门，`DEPT_AND_CHILDREN` 取所有所属部门及各自下级；多角色取并集，不做拒绝优先。查询层统一注入 `DataScope` 过滤，实体通过 `dept_id`/`created_by` 显式接入；v1 覆盖用户列表与审计日志。代价是没有拒绝规则、过滤必须一致落地；收益是语义简单，与多角色、多部门模型一致。
