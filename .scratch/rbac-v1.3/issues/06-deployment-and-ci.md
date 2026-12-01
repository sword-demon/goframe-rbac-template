# 06: 部署与 CI

**What to build:** 一套 Compose 能同时把管理面、调度进程和数据库拉起来并各自健康；CI 在 MySQL 与 PostgreSQL 两边都跑调度集成测试与覆盖率门禁，部署路径不再靠手工验证。

**Blocked by:** 02, 05.

**Status:** ready-for-agent

- [ ] 镜像产物包含调度进程的可执行文件，容器内可独立启动并通过健康检查。
- [ ] base Compose 与 PostgreSQL overlay 都新增调度服务，健康检查用就绪端点，启动顺序为迁移 → 种子 → API 与调度并行。
- [ ] kustomize base 增加调度进程的 Deployment，开发 overlay 仍可渲染。
- [ ] `SMOKE_DB=mysql` 与 `SMOKE_DB=postgres` 冒烟通过，且冒烟能观察到调度进程健康并至少产生一条执行记录。
- [ ] CI 的 integration matrix 在两库上都执行调度侧集成测试；覆盖率底线包含调度内核包，缺登记时契约检查失败。
- [ ] 前端构建不受影响（`npm run build`、`npm run test` 通过）。
