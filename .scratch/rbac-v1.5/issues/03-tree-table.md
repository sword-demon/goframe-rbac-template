# 03: 树表——层级、防环与删除保护

**What to build:** 对声明了 `tree` 的规格生成树形模块：`/<route>/tree` 返回嵌套结构，新增 / 修改沿祖先链防环，删除有子节点的行返回 409，数据权限先过滤行再建树。

**Blocked by:** 01.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] `tree.parentColumn` 自动成为表单字段（树形选择），列表隐藏；根值按列可空性用 0 / NULL。
- [ ] `GET /<route>/tree` 返回嵌套 `children`，按排序列再按 id 升序，全量不分页；原分页列表保留。
- [ ] 防环失败返回 `VALIDATION_TREE_CYCLE`（422），删除有子节点返回 `RBAC_TREE_HAS_CHILDREN`（409），不级联。
- [ ] 数据权限过滤后建树，父节点不可见的子节点提升为根。
- [ ] 前端用 `el-table` 的 `tree-props` 渲染，完成新增、编辑、删除。
- [ ] golden 覆盖树表 fixture；`tree` 包单测与 admin 集成测试通过。
