# 03: 职级与岗位纵切

**What to build:** 管理员可以维护职级与岗位，登录用户可以读取启用选项；两者都是组织元数据，不参与授权和数据权限；删除被用户引用的记录会被阻止。本票还建立用户与职级/岗位的数据结构，但用户接口的分配能力由 04 交付。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 新迁移创建 `sys_rank`、`sys_post`，为 `sys_user` 增加 `rank_id BIGINT NOT NULL DEFAULT 0`，创建 `sys_user_post` 关联表；提供可用 `down`，文档注明回滚会丢失分配数据。
- [x] 职级与岗位的创建、分页查询、编辑、删除可用；code 创建后不可变；code 在未删除记录中唯一。
- [x] 被未删除用户引用的职级/岗位删除返回 `409 RBAC_RANK_IN_USE` / `409 RBAC_POST_IN_USE`；未引用时可删除。
- [x] `GET /ranks/options` 与 `GET /posts/options` 对登录用户开放，只返回启用项并按 sort、id 排序。
- [x] 管理接口按 `rank:*`、`post:*` 做功能权限检查；变更写审计日志。
- [x] 种子新增示例职级与岗位，重复执行不产生重复行，不自动分配给管理员。
- [x] Casbin 与数据权限代码不读取职级/岗位；测试断言分配职级/岗位不会改变任何权限或数据范围。
- [x] 前端新增职级管理、岗位管理两个页面，按钮受 `v-permission` 控制。
- [x] 集成测试覆盖 CRUD、code 唯一、引用删除阻止、选项接口、权限允许/拒绝与审计。

## Answer

- 迁移 `000005_rank_post`（up/down）创建 `sys_rank`、`sys_post`、`sys_user_post`，并为 `sys_user` 增加 `rank_id`；down 为破坏性回滚，已在 `docs/migrations.md` 说明。
- 服务 `internal/service/rank`、`post` 实现 CRUD、code 不可变且未删除记录唯一、被未删除用户引用时删除返回 `RBAC_RANK_IN_USE`/`RBAC_POST_IN_USE`、选项接口只返回启用项、审计。
- Casbin 与数据权限代码不读取职级/岗位（ADR-0012）。
- 种子新增 P5/P6/M1 职级与 MANAGER/STAFF 岗位，不自动分配；前端 `RankList.vue`、`PostList.vue` 复用 `ReferenceTable.vue`。
- 验证：`TestRankPostAndUserAssignment` 覆盖 CRUD、引用删除阻止、选项过滤、用户分配与审计。
