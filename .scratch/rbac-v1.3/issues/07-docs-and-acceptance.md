# 07: 文档收口与全量验收

**What to build:** 双库行为、部署方式与运维边界在文档里一致可查，roadmap 反映交付状态；规格里的验收口径逐条有命令和结果，而不是只有一句「通过」。

**Blocked by:** 06.

**Status:** ready-for-agent

- [ ] `docs/roadmap.md` 把定时任务调度移入已交付并引用 ADR-0021 至 ADR-0023；规格状态改为已解决。
- [ ] `docs/testing.md` 记录调度单元测试、双库集成测试与覆盖率数字；`docs/deployment.md` 说明调度进程的部署、健康检查、日志与保留期。
- [ ] `AGENTS.md`、`README.MD` 中的进程列表、构建与启动命令准确（三个入口：admin、job、seed）。
- [ ] 规格的 13 组验收口径逐条附「命令 + 观察结果」，无法自动化的一条要写明手工步骤。
- [ ] `gofmt -l app`、`go build ./...`、`go vet ./...`、`go test ./...`、两库集成测试、两库冒烟、覆盖率门禁、前端构建全部通过。
