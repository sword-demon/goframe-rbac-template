# RBAC Admin v1.1 规格：基础数据模块

Status: resolved
Category: enhancement

## Problem Statement

v1 基线已经覆盖认证、授权、数据权限、脱敏与审计，但每个 fork 它的项目仍要重复实现四类最常见的后台基础数据：业务下拉用的**数据字典**、运行时开关用的**系统参数**、组织人事用的**职级**与**岗位**、以及地址选择用的**行政区划**。缺少这些模块时，二开者要么把选项硬编码进前端，要么在每次部署时手工改库，模板的「开箱可二开」承诺在第一批业务页面就会失效。

PostgreSQL 适配虽然在路线图 Next 中，但它与这四个模块的交付方式不同：现有迁移、种子、集成测试和 Compose 全部绑定 MySQL 方言，同时支持两种数据库需要双套迁移与双库测试，工作量接近四个模块之和。v1.1 先把业务模块做稳，把 PG 留给独立迭代。

## Solution

在 v1 的 RBAC 基线上增加四个**基础数据**模块，每个模块都是一条从迁移、服务、API、权限、审计到前端页面的完整纵切：

- **数据字典**：字典类型与字典项管理，前端按类型 code 获取启用项；不替代代码内系统枚举，不驱动业务分支。
- **系统参数**：单值运行配置管理，支持字符串、整数、布尔和 JSON 四种值类型；内置参数不可删除；公开参数可供登录用户读取。
- **职级与岗位**：职级决定员工层级（一人至多一个），岗位决定组织职务（一人可任多个）；两者都是组织元数据，不参与授权与数据权限。
- **行政区划**：内置省、市、区县三级区划数据，提供只读的懒加载树查询；数据随模板发布，通过幂等种子升级。

四个模块的管理权限都走功能权限，不需要超级管理员专属；所有变更写审计日志；数据字典与系统参数使用进程内缓存并在写入后失效。

PostgreSQL 适配记录为 ADR-0014，延后到 v1.2；v1.1 仍只支持 MySQL 8。

## User Stories

### 数据字典

1. As a 管理员, I want to create a 字典类型 with a stable code, name and status, so that business pages can fetch a coherent option set.
2. As a 管理员, I want to edit a 字典类型's name, status and remark without changing its code, so that renaming does not break frontend lookups.
3. As a 管理员, I want to delete a 字典类型 only when it has no items, so that dangling option sets cannot be created by accident.
4. As a 管理员, I want to add 字典项 with label, value, sort, tag color and status, so that dropdowns and tags render consistently.
5. As a 管理员, I want at most one default 字典项 per type, so that forms can preselect a sensible value.
6. As a 管理员, I want to edit a 字典项's label, sort, tag color, status and default flag, so that presentation can evolve.
7. As a 管理员, I want a 字典项's value to be immutable after creation, so that stored business data keeps its meaning.
8. As a 管理员, I want to delete a 字典项, so that obsolete options stop appearing.
9. As a 普通用户, I want to fetch the enabled items of a 字典类型 by code without dictionary management permission, so that forms can render options.
10. As a 普通用户, I want disabled 字典项 excluded from the lookup response, so that retired values cannot be chosen.
11. As a 审计员, I want every 字典类型 and 字典项 change recorded with actor and target, so that option changes are traceable.
12. As a 二次开发者, I want dictionary lookups to be cached per code, so that every form render does not hit the database.

### 系统参数

13. As a 管理员, I want to create a 系统参数 with a stable key, name, value type and group, so that runtime behavior can be changed without a deployment.
14. As a 管理员, I want to edit a 系统参数's value and metadata but not its key or value type, so that code references stay valid.
15. As a 管理员, I want invalid values rejected according to the declared value type, so that a bad parameter cannot crash the process later.
16. As a 管理员, I want to delete a non-built-in 系统参数, so that stale parameters do not accumulate.
17. As a 管理员, I want built-in parameters to be undeletable but editable, so that system-critical settings cannot disappear.
18. As a 管理员, I want to mark a 系统参数 as public, so that the frontend can read safe values such as the system name.
19. As a 普通用户, I want to list public parameters without configuration permission, so that the shell can render system-level text.
20. As a 运维, I want audit log retention to come from a built-in parameter, so that retention can be changed without rebuilding the image.
21. As a 审计员, I want every 系统参数 change recorded, so that configuration drift is auditable.
22. As a 二次开发者, I want a typed read API for parameters, so that services do not parse raw strings in every caller.

### 职级与岗位

23. As a 管理员, I want to create a 职级 with a stable code, name, sort and status, so that employee levels can be standardized.
24. As a 管理员, I want to edit a 职级's name, sort, status and remark without changing its code, so that labels can evolve.
25. As a 管理员, I want to delete a 职级 only when no user holds it, so that references stay valid.
26. As a 管理员, I want to create a 岗位 with a stable code, name, sort and status, so that organizational titles can be standardized.
27. As a 管理员, I want to edit a 岗位's name, sort, status and remark without changing its code.
28. As a 管理员, I want to delete a 岗位 only when no user holds it, so that references stay valid.
29. As a 管理员, I want to assign at most one 职级 and multiple 岗位 when creating or editing a 用户, so that personnel data reflects the organization.
30. As a 管理员, I want to see a 用户's 职级 and 岗位 in the user list and detail, so that I can review assignments without opening each record.
31. As a 管理员, I want disabled 职级 or 岗位 to remain valid on existing users but unavailable for new assignment, so that retiring a title does not break history.
32. As a 安全负责人, I want 职级 and 岗位 never to grant permissions or widen data scope, so that authorization has a single source of truth.
33. As a 审计员, I want 职级 and 岗位 changes and user assignment changes recorded, so that organizational edits are traceable.
34. As a 普通用户, I want to fetch enabled 职级 and 岗位 options for the user form, so that selection lists are current.

### 行政区划

35. As a 管理员, I want to browse 行政区划 as a lazy-loaded tree of provinces, cities and districts, so that large datasets do not load at once.
36. As a 二次开发者, I want to query children by parent 区划代码, so that address pickers can load level by level.
37. As a 二次开发者, I want a region's level and parent code in the response, so that I can validate selections.
38. As a 交付工程师, I want 行政区划 data bundled with the template, so that a fresh deployment has address data without an external service.
39. As a 交付工程师, I want the region seed to be idempotent and non-destructive, so that repeated deployments do not duplicate or overwrite data.
40. As a 交付工程师, I want the bundled region data version documented, so that I know when to refresh it.
41. As a 安全负责人, I want region data to be read-only in the admin console, so that seed upgrades cannot silently overwrite edits.

### 通用

42. As a 管理员, I want new menus and buttons granted through the existing role and permission model, so that access control stays uniform.
43. As a 普通用户, I want menus I was not granted to stay hidden, so that the console reflects my access.
44. As an 审计员, I want new module changes to use stable action names, so that queries and alerts can rely on them.
45. As a 二次开发者, I want all new APIs to follow the `/api/v1` envelope, business-code and pagination conventions, so that clients need no special cases.
46. As a 交付工程师, I want the new schema in up/down migrations, so that environments can roll forward and back predictably.
47. As a 交付工程师, I want v1.1 to remain MySQL-only with PostgreSQL documented as a v1.2 item, so that deployment scope stays honest.
48. As a 二次开发者, I want reference-data changes to keep generated DAO/DO/entity untouched by hand, so that schema changes remain reproducible.

## Implementation Decisions

### Scope and Architecture

- v1.1 只包含数据字典、系统参数、职级岗位、行政区划四项；PostgreSQL 延后到 v1.2，遵循 ADR-0014。
- 四个模块都是**基础数据**；其中数据字典、职级、岗位、行政区划是**参考数据**，系统参数是运行时配置。
- 继续遵守 ADR-0001 至 ADR-0013；新增决策见 ADR-0011（字典与参数职责分离、进程内缓存）、ADR-0012（职级岗位不参与授权）、ADR-0013（内置三级区划）。
- 后端仍为模块化单体；每个模块拥有独立的 `api/<module>/v1`、`internal/controller/<module>`、`internal/service/<module>`，在 `internal/service/container` 中装配。
- 结构变更通过新的 `golang-migrate` 迁移；生成代码只通过 `make dao` / `make ctrl` / `make service` 更新。
- 不引入 Redis、消息队列或外部区划服务。

### 数据模型

所有业务表使用 `BIGINT AUTO_INCREMENT` 主键、`created_at`/`updated_at` DATETIME、`deleted_at BIGINT NOT NULL DEFAULT 0` 软删除哨兵（遵循 ADR-0008），不建数据库外键。关联表使用硬删除。

**字典类型 `sys_dict_type`**：`id`、`code VARCHAR(64)`、`name VARCHAR(128)`、`status TINYINT`、`remark VARCHAR(255)`、时间戳、`deleted_at`；唯一键 `(code, deleted_at)`。

**字典项 `sys_dict_item`**：`id`、`type_id BIGINT`、`label VARCHAR(128)`、`value VARCHAR(128)`、`sort INT`、`tag_color VARCHAR(32)`、`is_default TINYINT`、`status TINYINT`、`remark`、时间戳、`deleted_at`；唯一键 `(type_id, value, deleted_at)`；索引 `type_id`。同一类型最多一个默认项，由服务层在事务中保证。

**系统参数 `sys_config`**：`id`、`config_key VARCHAR(128)`、`config_value TEXT`、`value_type VARCHAR(16)`、`group_name VARCHAR(64)`、`name VARCHAR(128)`、`remark`、`builtin TINYINT`、`public TINYINT`、时间戳、`deleted_at`；唯一键 `(config_key, deleted_at)`。`value_type` 取值 `string`、`int`、`bool`、`json`。

**职级 `sys_rank`**：`id`、`code VARCHAR(64)`、`name VARCHAR(128)`、`sort INT`、`status TINYINT`、`remark`、时间戳、`deleted_at`；唯一键 `(code, deleted_at)`。

**岗位 `sys_post`**：字段与职级一致，唯一键 `(code, deleted_at)`。

**任职 `sys_user_post`**：`user_id`、`post_id`、`created_at`；主键 `(user_id, post_id)`，索引 `post_id`；硬删除。

**用户职级**：`sys_user` 增加 `rank_id BIGINT NOT NULL DEFAULT 0`，0 表示未设置；不建外键。用户软删除时在同一事务中硬删除其 `sys_user_post` 行，与现有部门关联处理一致。

**行政区划 `sys_region`**：`code CHAR(6)` 主键、`parent_code CHAR(6)`、`name VARCHAR(64)`、`level TINYINT`（1 省、2 市、3 区县）、`sort INT`、时间戳；索引 `parent_code`。区划由种子维护，不做软删除，不提供写接口。

**迁移**：`000003_dictionary`、`000004_config`、`000005_rank_post`、`000006_region`，每个都提供 `up` 与 `down`。`000005` 的 `down` 会删除 `sys_user.rank_id` 与任职表，属于破坏性回滚，文档中注明。

### API Contracts

所有接口沿用 `/api/v1`、`{code, message, data}`、分页 `page`/`pageSize`、空数组不返回 `null`、`X-Request-Id` 的既有约定。

**数据字典**

- `GET /dicts`：分页查询字典类型，支持 `keyword`、`status`；需 `dict:list`。
- `POST /dicts`：创建类型，code 必填且唯一；需 `dict:create`，返回 `201`。
- `PUT /dicts/{id}`：修改 name、status、remark；code 不可变；需 `dict:update`。
- `DELETE /dicts/{id}`：类型下存在未删除项时返回 `409 RBAC_DICT_TYPE_IN_USE`；需 `dict:delete`。
- `GET /dicts/{code}`：登录用户可读；只返回启用类型及其启用项，按 sort、id 排序；类型不存在或停用时返回 `404`。
- `GET /dicts/{id}/items`：管理视图，返回全部项含停用项；需 `dict:list`。
- `POST /dicts/{id}/items`：创建项；需 `dict:create`。
- `PUT /dict-items/{id}`：修改 label、sort、tagColor、status、isDefault、remark；value 不可变；需 `dict:update`。
- `DELETE /dict-items/{id}`：需 `dict:delete`。
- 设置默认项时清除同类型其他默认项，与当前操作同一事务。

**系统参数**

- `GET /configs`：分页查询，支持 `keyword`、`group`、`builtin`；需 `config:list`。
- `POST /configs`：创建，key 唯一，`builtin` 固定为 0；需 `config:create`。
- `PUT /configs/{id}`：修改 value、name、group、public、remark；key 与 valueType 不可变；需 `config:update`。
- `DELETE /configs/{id}`：内置参数返回 `409 RBAC_CONFIG_BUILTIN`；需 `config:delete`。
- `GET /configs/public`：登录用户可读；返回 public=1 且未删除参数的 key 与类型化 value。
- 写入时按 valueType 校验：string 长度不超过 1024；int 为十进制整数；bool 为 `true`/`false`；json 为合法 JSON。非法值返回 `422`，业务码 `VALIDATION_INVALID_CONFIG_VALUE`。

**职级与岗位**

- `GET /ranks`、`POST /ranks`、`PUT /ranks/{id}`、`DELETE /ranks/{id}`：分页查询支持 `keyword`、`status`；code 不可变；被非删除用户引用时删除返回 `409 RBAC_RANK_IN_USE`。
- `GET /posts`、`POST /posts`、`PUT /posts/{id}`、`DELETE /posts/{id}`：同上；被非删除用户引用时返回 `409 RBAC_POST_IN_USE`。
- `GET /ranks/options`、`GET /posts/options`：登录用户可读，只返回启用项，按 sort、id 排序。
- 权限码：`rank:list|create|update|delete`、`post:list|create|update|delete`。

**行政区划**

- `GET /regions?parentCode=000000`：返回直接子级；`parentCode` 省略时返回省级；登录用户可读，需 `region:list`。
- `GET /regions/{code}`：返回单个区划；不存在返回 `404`。
- 不提供创建、修改、删除接口。

**用户接口扩展**

- 用户创建与更新请求增加 `rankId`（int64，0 表示无）与 `postIds`（int64 数组）。
- 用户列表与详情返回 `rankId`、`rankName`、`postIds`，并返回 `posts`（id、code、name），便于表格展示。
- 分配时校验职级/岗位存在；新分配只允许启用项；已停用项可以保留在原用户上。
- 删除用户时硬删除其任职行；删除职级/岗位时只统计未删除用户。
- 用户列表暂不新增按职级或岗位过滤，避免扩大范围。

### Permissions, Menus and Audit

- 在「系统管理」下新增五个菜单：数据字典（`menu:system:dict`）、系统参数（`menu:system:config`）、职级管理（`menu:system:rank`）、岗位管理（`menu:system:post`）、行政区划（`menu:system:region`），排在其他菜单之后。
- 功能权限码：`dict:list|create|update|delete`、`config:list|create|update|delete`、`rank:list|create|update|delete`、`post:list|create|update|delete`、`region:list`。
- 登录用户可读的接口（字典按 code、公开参数、职级/岗位选项、区划）只要求认证，不要求功能权限；区划树仍要求 `region:list`，因为它只服务管理页面。
- 所有管理操作在控制器层显式 `authz.Require`，默认拒绝。
- 审计 action 使用稳定名称：`dict.type.create|update|delete`、`dict.item.create|update|delete`、`config.create|update|delete`、`rank.create|update|delete`、`post.create|update|delete`、`user.rank`、`user.posts`。用户创建/更新已产生的 `user.*` 审计保持原样。
- 四个模块都不接数据权限。

### Caching

- 字典按类型 code 缓存启用项，参数按 key 缓存类型化值；TTL 5 分钟，写入成功后主动失效。
- 缓存位于进程内，不引入 Redis；v1.1 按单实例部署假设，多副本一致性列为后续演进。
- 缓存未命中时回源数据库；数据库错误不得缓存。
- 公开参数与业务字典读取走同一缓存。

### Seed

- 种子保持幂等，可重复执行。
- 新增内置参数：`audit.retentionDays`（int，180，builtin，非 public）、`system.name`（string，`RBAC 管理后台`，public）。
- 新增示例字典类型 `notice_type`（通知、公告），用于演示字典消费，不接管系统枚举。
- 新增示例职级 `P5`、`P6`、`M1` 与岗位 `MANAGER`（部门经理）、`STAFF`（职员）；不自动分配给管理员。
- 行政区划数据以独立数据文件随模板提供，种子按代码插入缺失行、不覆盖已存在行；数据版本与来源记录在文件头部和部署文档中。省级、市级代码补齐为 6 位（如 `11` → `110000`），区县代码保持原值。
- 种子不覆盖管理员对字典、参数、职级、岗位的后续修改；内置参数只在缺失时插入。

### Frontend

- 新增页面：系统管理下的数据字典、系统参数、职级管理、岗位管理、行政区划。
- 数据字典页：左侧类型列表（可分页或搜索），右侧所选类型的字典项表格；类型与项分别有新增、编辑、删除入口。
- 系统参数页：分页表格，按分组和关键字筛选；内置参数显示标识且隐藏删除按钮。
- 职级、岗位页：分页表格 + 新增/编辑弹窗；删除前提示引用冲突错误。
- 行政区划页：懒加载树或级联展示，只读；展示代码、名称、层级。
- 用户表单增加职级单选与岗位多选；用户列表展示职级名称与岗位名称。
- 新增类型化 API 客户端与前端 composable（如按 code 加载字典），封装缓存与错误处理；遵循 `web/src/packages/README.md` 的深模块约定。
- 所有新按钮使用现有 `v-permission` 指令；菜单由后端动态路由提供，不在前端硬编码权限。

### Documentation

- 更新 `docs/data-model.md`、`docs/api-conventions.md`、`docs/migrations.md`、`docs/deployment.md`、`docs/testing.md` 和 `docs/roadmap.md`。
- 路线图把四个模块移入 v1.1 已交付内容，PostgreSQL 保留在 Next，并注明由 ADR-0014 约束。
- 记录区划数据来源、版本、6 位代码补齐规则和升级方法。

## Testing Decisions

### Seams

1. **主 seam：真实 MySQL 8 + 真实 HTTP**。复用现有 `app/admin/integration` harness，新增模块的 CRUD、权限、缓存失效、种子幂等和用户分配都在这一层验证。断言 HTTP 状态码、稳定业务码、响应数据和数据库可观察结果，不直接调用 service。
2. **单元 seam：纯逻辑**。值类型校验、默认项唯一性辅助逻辑、区划数据归一化、缓存失效工具使用表驱动单测。
3. **前端 seam：Vitest 纯逻辑**。字典/选项加载 composable、区划树构建与懒加载状态、用户表单的职级岗位映射使用 Vitest；浏览器 E2E 不在本规格内。

### What Makes a Good Test

- 只测试外部可观察行为：HTTP 契约、权限结果、可见数据、缓存效果和审计记录。
- 每个受保护接口同时覆盖允许与拒绝两侧；拒绝侧断言 `403` 与稳定业务码。
- 缓存测试必须证明：第一次读取回源、第二次读取命中、写入后读到新值。
- 种子测试连续执行两次，断言无重复行且管理员修改不被覆盖。
- 删除冲突测试覆盖「被引用」和「未被引用」两侧。
- 区划测试覆盖省级、市级、区县三级父子关系与非法 parentCode。
- 用户分配测试覆盖一职级、多岗位、停用项保留、删除引用阻止。

### Modules to Test

- 数据字典：类型与项 CRUD、code 唯一、value 不可变、默认项唯一、删除冲突、按 code 查询只返回启用项、缓存失效、审计。
- 系统参数：四种值类型校验、key 唯一、key/valueType 不可变、内置不可删、public 读取、缓存失效、审计、保留天数参数驱动清理。
- 职级岗位：CRUD、code 唯一、引用删除阻止、选项接口、用户创建/更新分配、用户列表/详情返回、用户软删除清理任职、审计。
- 行政区划：三级父子查询、省级默认、非法 parentCode、单个查询、种子幂等与不覆盖、只读（写接口 404）。
- 通用：新菜单与权限种子幂等、非授权用户访问返回 `403`、所有新 API 响应包含请求 ID。

### Prior Art

- `app/admin/integration` 的认证、授权、数据权限、脱敏场景。
- `internal/service/dept` 的树构建与删除冲突模式。
- `internal/service/mask` 与 token hash 的单元测试风格。
- `web` 现有 tree helper 与 `v-permission` 测试。

## Out of Scope

- PostgreSQL、Oracle、SQL Server、SQLite 适配；v1.1 仍为 MySQL 8。PG 见 ADR-0014，计划在 v1.2。
- 行政区划的街道/乡镇四级数据、在线更新、导入界面和与部门/用户的地址关联。
- 用数据字典替代系统枚举，或让业务逻辑读取字典做分支。
- 字典与参数的跨实例缓存一致性、Redis、缓存预热和多副本部署。
- 用户列表按职级/岗位过滤、职级岗位历史、职级与薪酬体系关联。
- 职级/岗位参与 Casbin 授权或数据权限。
- 浏览器 E2E、国际化、移动端适配。
- 代码生成器、定时任务调度、多租户。

## Further Notes

- 行政区划数据来自国家统计局公开行政区划代码，经 `modood/Administrative-divisions-of-China` 数据集整理；模板记录抓取版本与生成方式。省级、市级原始代码为 2 位/4 位，入库时右补零到 6 位。
- 内置参数 `audit.retentionDays` 接管现有审计清理的保留天数；迁移时保留原默认值 180，避免行为漂移。
- 字典与参数的进程内缓存失效必须在数据库事务提交后执行，避免回滚后缓存已失效但库未变。
- 用户职级使用 `rank_id=0` 表示未设置，避免把 `NULL` 引入现有实体生成代码。
- 本规格由 v1.1 范围确认与第一轮设计问题产生；ADR-0011 至 ADR-0014 记录关键取舍。
