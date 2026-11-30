# 07: v1.2 文档收口与全量验收

**What to build:** 双库行为、命令与边界在文档中一致可查，roadmap 反映交付状态；全量构建、测试、覆盖率、双库集成与两种 Compose 冒烟通过，12 组验收口径逐条有证据。

**Blocked by:** 01, 02, 03, 04, 05, 06.

**Status:** ready-for-agent

- [ ] `docs/roadmap.md` 将 PostgreSQL 移入已交付，引用 ADR-0015～0020。
- [ ] `docs/testing.md` 移除「规划」措辞并记录实际验收证据；`docs/deployment.md` 改为 CSV 路径与双库备份/升级说明。
- [ ] `docs/migrations.md`、`README.MD`、`AGENTS.md` 中与双库命令相关的内容准确。
- [ ] `gofmt -l app`、`go build ./...`、`go vet ./...`、`go test ./...` 通过。
- [ ] `hack/test-coverage.sh` 两库各自 ≥70%；`make test-integration` 与 `make test-integration-pg` 通过。
- [ ] `SMOKE_DB=mysql` 与 `SMOKE_DB=postgres` 的 Compose 冒烟通过（Docker 可用时）。
- [ ] 前端 `npm run build` 不受影响。
- [ ] 规格的 12 组验收口径逐条记录证据。

## Answer

（实现后补充）
