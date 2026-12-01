# 06: v1.1 文档、路线图与全量验证

**What to build:** v1.1 的四个模块在文档中可被交付工程师和二次开发者理解，路线图反映实际交付状态，全量构建、测试、覆盖率与 Compose 冒烟通过。

**Blocked by:** 01, 02, 03, 04, 05.

**Status:** resolved
**Category:** enhancement

- [x] `docs/data-model.md` 增加四组表及用户扩展字段。
- [x] `docs/api-conventions.md` 增加新端点与业务码。
- [x] `docs/migrations.md` 记录 000003–000006 与破坏性回滚说明。
- [x] `docs/deployment.md` 记录区划种子、数据版本与升级方法。
- [x] `docs/testing.md` 增加 v1.1 验收场景。
- [x] `docs/roadmap.md` 将四个模块移入已交付，PostgreSQL 保留在 Next 并引用 ADR-0014。
- [x] `gofmt -l app`、`go vet ./...`、`go build ./...`、`go test ./...` 通过。
- [x] `hack/test-coverage.sh` 通过；服务层覆盖率目标保持 70%。
- [x] `hack/smoke-compose.sh` 或等价 Compose 冒烟通过（如本机 Docker 可用）。
- [x] 每个实现票完成后的 code-review 发现已处理或记录。

## Answer

- 文档更新：`data-model.md`（七张新表与关系）、`api-conventions.md`（v1.1 端点与五个业务码）、`migrations.md`（000003–000006、破坏性回滚、区划种子）、`deployment.md`（区划种子/版本/升级）、`testing.md`（v1.1 验收场景与已实现测试）、`roadmap.md`（四模块移入 v1.1，PostgreSQL 保留 Next 并引用 ADR-0014）。
- 验证通过：`gofmt -l app` 干净、`go build ./...`、`go vet ./...`、`go test ./...`；`hack/test-coverage.sh` 服务层 70.8%、authz 91.1%；`hack/smoke-compose.sh` 通过（含 migrate up/down 与幂等 seed）；前端 `npm run check`、41 个 Vitest、`npm run build` 通过。
- Code review 两轴发现已处理：公开参数缓存、`system.name` 改为内置、`GET /dicts/{id}` 文档修正、停用项展示、区划版本记录、种子幂等与缓存/拒绝测试补强、字典包接入实际页面。
