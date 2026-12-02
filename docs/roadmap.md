# Roadmap

## Now: v1 基线

- 单租户私有化部署
- API Token 认证（访问令牌 + 刷新令牌）
- 登录、用户、角色、菜单、部门管理
- 按钮与接口权限
- 前端动态菜单路由与按钮权限
- 行级数据权限
- 敏感字段脱敏
- 审计日志
- MySQL
- Docker Compose 启动（可选 Dokploy）
- Swagger 文档与种子数据

## v1.1: 基础数据（已交付）

- 数据字典（`sys_dict_type` / `sys_dict_item`，5 分钟进程内缓存）
- 系统参数（`sys_config`，类型校验，内置参数保护，公开参数）
- 职级与岗位（`sys_rank` / `sys_post` / `sys_user_post`，不参与授权）
- 行政区划（`sys_region`，内嵌 3347 行省市区三级只读数据）
- 详见 ADR-0011、ADR-0012、ADR-0013

## v1.2: PostgreSQL 双库（已交付）

- PostgreSQL 17 与 MySQL 8 同级为**受支持数据库**；同一二进制按 `DATABASE_DSN` scheme 选择方言，MySQL 仍是默认（ADR-0015）
- 迁移按方言分目录、版本号一一对应（ADR-0016）
- 种子与查询方言无关；区划改为内嵌 CSV + 方言 upsert（ADR-0017）
- 集成测试、Compose 冒烟与 CI 双库 matrix，覆盖率门禁两库都执行（ADR-0018）
- 标识列在 PostgreSQL 用 `citext` 对齐大小写不敏感语义（ADR-0019）
- 不提供 MySQL→PostgreSQL 数据迁移；PG 面向新建或空库（ADR-0020）
- 验收证据见 [testing.md](testing.md) 的 v1.2 小节

## v1.3: 定时任务调度（已交付）

- 独立 `app/job` 进程负责调度与执行，admin 只提供管理面（[ADR-0021](adr/0021-scheduler-runs-in-a-dedicated-job-process.md)）
- 任务只来自代码注册表，数据库保存调度配置与执行记录（[ADR-0022](adr/0022-tasks-come-from-a-code-registry.md)）
- 执行记录即队列：`FOR UPDATE SKIP LOCKED` 认领并持租约，默认禁止重叠（[ADR-0023](adr/0023-runs-queue-through-sys-job-run.md)）
- 权限码 `job:list` / `job:update` / `job:run`；配置变更与手动触发写审计
- 前端「系统监控 → 任务调度」页与执行记录页
- 调度进程可独立部署：镜像、Compose 服务、kustomize Deployment，健康检查走 `/readyz`
- 规格：[`.scratch/rbac-v1.3/spec.md`](../.scratch/rbac-v1.3/spec.md)（已解决）
- 验收证据见 [testing.md](testing.md) 的 v1.3 小节

## v1.4: 代码生成器（已交付）

- 开发期 CLI `app/codegen`（`init` / `generate` / `validate`），不进镜像、不挂 admin API（[ADR-0024](adr/0024-codegen-is-a-dev-time-cli.md)）
- 输入是已存在的表加一份提交进仓库的模块规格；表给物理结构，规格给界面语义（[ADR-0026](adr/0026-module-spec-is-separate-from-table-schema.md)）
- 产出单表 CRUD 的完整垂直切片：Go 的 api / controller / service、路由与菜单权限种子，Vue 的视图、API client 与类型；DAO 交给 `gf gen dao`
- 新模块只经扩展点注册（路由注册包、seed 追加列表、scope 收集点、前端 `import.meta.glob`），不再改共享文件（[ADR-0025](adr/0025-generated-modules-register-through-extension-points.md)）
- 支持漂移检测与 `--refresh` 合并、模板覆盖；MySQL 8 与 PostgreSQL 17 同级
- 规格：[`.scratch/rbac-v1.4/spec.md`](../.scratch/rbac-v1.4/spec.md)（已解决）
- 验收证据见 [testing.md](testing.md) 的 v1.4 小节

## v1.5: 代码生成器增强（已交付）

- 规格升级到 `version: 2`，新增主子表（`details`，最多 3 张子表，diff 保存与级联删除）、树表（`tree`，祖先链防环与有子节点删除保护）、导入导出（`import` / `export`，整批事务与逐行错误）与批量操作（`batchField`，单次 500 条上限、整批事务、一条汇总审计）（[ADR-0027](adr/0027-codegen-v2-composition-and-shared-runtime.md)）
- 共享运行时放在 `app/admin/internal/service/` 的 `aggregate`、`tree`、`sheet`、`batch` 四个包；生成代码只做装配
- `dataScope: dept` 的 v2 模块必须把 `dept_id` 声明为表单字段；create 与导入写入 `created_by` 和范围内的 `dept_id`
- 新增业务码 `VALIDATION_TREE_CYCLE`、`VALIDATION_IMPORT_ROWS`、`VALIDATION_EXPORT_ROWS`、`VALIDATION_BATCH_SIZE`（422）与 `RBAC_TREE_HAS_CHILDREN`（409）
- 五个 fixture 的全产物 golden、CLI 失败路径与双库 CI matrix 锁住产物与行为
- 规格：[`.scratch/rbac-v1.5/spec.md`](../.scratch/rbac-v1.5/spec.md)（已解决）
- 验收证据见 [testing.md](testing.md) 的 v1.5 小节

## Next

- 待规划

## Later

- 多租户
- Oracle、SQL Server、SQLite 适配
- 数据中台分析能力
- 第三方 API 响应加密（按需）
- 微服务拆分
- 工作流引擎
