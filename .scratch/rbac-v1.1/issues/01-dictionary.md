# 01: 数据字典纵切

**What to build:** 管理员可以维护字典类型与字典项，登录用户可以按类型 code 获取启用项；字典变更写审计日志，读取走进程内缓存且写入后失效。这条纵切覆盖迁移、服务、API、权限、种子、前端页面与集成测试。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 新迁移创建 `sys_dict_type`、`sys_dict_item`，含 `(code, deleted_at)` 与 `(type_id, value, deleted_at)` 唯一键，提供可用 `down`。
- [x] 字典类型创建、分页查询、编辑、删除可用；code 创建后不可变；存在字典项时删除返回 `409 RBAC_DICT_TYPE_IN_USE`。
- [x] 字典项创建、管理列表、编辑、删除可用；value 创建后不可变；同一类型最多一个默认项，设置默认项在事务内清除其他默认项。
- [x] `GET /dicts/{code}` 对登录用户开放，只返回启用类型与启用项；类型不存在或停用返回 `404`。
- [x] 管理接口按 `dict:list|create|update|delete` 做功能权限检查，拒绝侧返回 `403`。
- [x] 字典类型与字典项变更写入稳定 action 的审计日志。
- [x] 按 code 的读取有进程内缓存，写入提交后失效；集成测试证明回源、命中与失效。
- [x] 种子新增示例字典类型与项，重复执行不产生重复行。
- [x] 前端新增数据字典页面，可管理类型与项，按钮受 `v-permission` 控制，菜单由种子提供。
- [x] 集成测试覆盖 CRUD、唯一约束、删除冲突、默认项唯一、权限允许/拒绝、缓存与审计。

## Answer

- 迁移 `000003_dictionary`（up/down）创建 `sys_dict_type`、`sys_dict_item`，唯一键含 `deleted_at` 哨兵。
- 服务 `internal/service/dict` 实现类型/项 CRUD、`value` 不可变、默认项事务内唯一、删除冲突 `RBAC_DICT_TYPE_IN_USE`、审计 `dict.type.*`/`dict.item.*`、5 分钟 `refcache` 缓存并在写入后失效。
- API `GET/POST /dicts`、`PUT/DELETE /dicts/{id}`、`GET/POST /dicts/{id}/items`、`PUT/DELETE /dict-items/{id}`；`GET /dicts/{code}` 仅返回启用类型与项，未认证之外无需功能权限。
- 种子新增 `notice_type` 字典（通知/公告），幂等；前端 `DictList.vue` 管理类型与项，按钮受 `v-permission` 控制。
- 验证：`TestDictionaryLifecycleAndCache` 覆盖 CRUD、默认项替换、value 不可变、删除冲突、缓存失效、审计；`TestReferenceDataDefaultDeny` 覆盖 403。
