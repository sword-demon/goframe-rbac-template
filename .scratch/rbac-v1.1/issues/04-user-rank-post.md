# 04: 用户职级与岗位分配

**What to build:** 创建或编辑用户时可以设置一个职级和多个岗位；用户列表与详情返回职级、岗位；删除用户时清理任职关系；新分配只允许启用项，已停用的已有分配保持不变。授权与数据权限不受影响。

**Blocked by:** 03 (职级与岗位纵切).

**Status:** resolved
**Category:** enhancement

- [x] 用户创建与更新请求接受 `rankId` 与 `postIds`；职级必须存在，岗位必须存在且去重。
- [x] 新分配拒绝停用的职级/岗位；未修改的已有停用分配可以保留。
- [x] 用户列表与详情返回 `rankId`、`rankName`、`postIds` 与 `posts`（id、code、name）。
- [x] 用户软删除在同一事务中硬删除 `sys_user_post` 行；职级引用计数只统计未删除用户。
- [x] 用户创建、更新与分配写审计日志；分配动作使用 `user.rank`、`user.posts`。
- [x] 分配职级/岗位不改变 Casbin 权限与数据权限；测试覆盖允许与拒绝两侧。
- [x] 前端用户表单增加职级单选与岗位多选，列表展示职级与岗位；选项通过选项接口加载。
- [x] 集成测试覆盖创建/更新分配、去重、停用项处理、列表/详情返回、删除清理与审计。

## Answer

- 用户创建/更新载荷接受 `rankId` 与 `postIds`；职级必须存在，岗位去重且必须存在；新分配拒绝停用项，已存在的停用分配可保留。
- 列表与详情返回 `rankId`、`rankName`、`postIds`、`posts`；`sys_user_post` 在用户软删除事务内硬删除，职级引用计数只统计未删除用户。
- 审计动作 `user.rank`、`user.posts`；分配不改变 Casbin 权限与数据范围。
- 前端用户表单增加职级单选与岗位多选，停用项以「已停用」保留展示（`utils/reference.ts`，含单测）。
- 验证：`TestRankPostAndUserAssignment` 覆盖去重、停用规则、软删除清理、审计。
