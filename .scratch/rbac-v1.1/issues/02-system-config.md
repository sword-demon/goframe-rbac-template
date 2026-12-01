# 02: 系统参数纵切

**What to build:** 管理员可以维护单值系统参数，写入按值类型校验；内置参数不可删除但可改值；登录用户可以读取公开参数；审计日志保留天数改由内置参数驱动。读取走进程内缓存，写入后失效。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 新迁移创建 `sys_config`，含 `(config_key, deleted_at)` 唯一键，提供可用 `down`。
- [x] 参数创建、分页查询、编辑、删除可用；key 与 valueType 创建后不可变；`builtin` 不能通过 API 创建。
- [x] 值类型 `string`、`int`、`bool`、`json` 校验可用；非法值返回 `422 VALIDATION_INVALID_CONFIG_VALUE`。
- [x] 内置参数删除返回 `409 RBAC_CONFIG_BUILTIN`，但允许修改值。
- [x] `GET /configs/public` 对登录用户开放，只返回 public 参数的 key 与类型化 value。
- [x] 管理接口按 `config:list|create|update|delete` 做功能权限检查。
- [x] 变更写审计日志；读取按 key 缓存，写入提交后失效。
- [x] 种子新增内置参数 `audit.retentionDays`（int，180）与公开参数 `system.name`，重复执行不重复插入、不覆盖现有值。
- [x] 审计清理任务从 `audit.retentionDays` 读取保留天数，非法或缺失时回退到 180。
- [x] 前端新增系统参数页面，内置参数隐藏删除按钮；按钮受 `v-permission` 控制。
- [x] 集成测试覆盖四种值类型、唯一约束、内置保护、public 读取、权限允许/拒绝、缓存失效与清理参数生效。

## Answer

- 迁移 `000004_config`（up/down）创建 `sys_config`，`(config_key, deleted_at)` 唯一。
- 服务 `internal/service/config` 实现 CRUD、`string/int/bool/json` 校验与类型化转换、`key`/`valueType` 不可变、内置删除 `RBAC_CONFIG_BUILTIN`、审计 `config.*`。
- 参数按 key 缓存类型化值，`GET /configs/public` 列表同样走缓存，写入后同时失效两者。
- 种子写入内置参数 `audit.retentionDays`（int，180）与公开参数 `system.name`（string，public，builtin）；审计清理从 `GetInt` 读取，缺失或非法回退 180。
- 前端 `ConfigList.vue` 按类型渲染值输入，内置参数隐藏删除；布局品牌名与欢迎页读取公开参数。
- 验证：`TestConfigLifecycleAndPublicValues` 覆盖四种类型、公开读取与缓存失效、内置保护、审计；单元测试覆盖 `validateValue`/`convert`。
