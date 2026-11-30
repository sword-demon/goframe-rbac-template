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

## Next

- PostgreSQL 适配（v1.2，规格已定：ADR-0015 至 ADR-0020，`.scratch/rbac-v1.2/spec.md`）

## Later

- 代码生成器
- 定时任务调度
- 多租户
- Oracle、SQL Server、SQLite 适配
- 数据中台分析能力
- 第三方 API 响应加密（按需）
- 微服务拆分
- 工作流引擎
