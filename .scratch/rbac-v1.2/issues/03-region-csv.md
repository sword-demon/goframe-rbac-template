# 03: 区划单一 CSV 来源与双方言 upsert

**What to build:** 3347 行行政区划只维护一份内嵌 CSV，种子在两库上按方言 upsert，重复执行不产生重复行、不覆盖手工修改。

**Blocked by:** 01, 02.

**Status:** resolved
**Category:** enhancement

- [x] `hack/gen-regions.py` 生成 CSV（保留来源、版本、抓取日期文件头），不再生成 MySQL SQL。
- [x] 种子内嵌 CSV 并在 Go 中解析；MySQL 用 `ON DUPLICATE KEY UPDATE code = code`，PostgreSQL 用 `ON CONFLICT (code) DO NOTHING`。
- [x] `seeddata_test.go` 改读 CSV，仍断言 3347 行、31 个省级、无重复代码、父子层级完整。
- [x] 两库各执行两次 `go run ./cmd/seed`，行数稳定：字典类型 1、字典项 2、职级 3、岗位 2、区划 3347、管理员 1、`super_admin` 1、Casbin 策略 1。
- [x] 手工修改过的行不被重复种子覆盖；种子失败时整批回滚。

## Answer

**做了什么**

- `hack/gen-regions.py` 改为输出 CSV：`python3 hack/gen-regions.py <pca-code.json> <output.csv>`。文件头沿用 v1.1 的 SQL 注释内容（数据集、`Version: YYYY.MM (retrieved YYYY-MM-DD; N province/city/district rows, M provinces)`、来源），只是前缀从 `--` 换成 `#`；随后是列名行 `code,parent_code,name,level,sort`，再是数据行。分省/市/区三级、9 位街道码丢弃的规则不变，`lineterminator="\n"` 保证 diff 稳定。
- 仓库没有 `pca-code.json`，用一次性脚本（跑完即删，未入库）从 `app/admin/internal/boot/seeddata/regions.sql` 反解出 `regions.csv`：3347 行、31 个省级，列序与插入列一致；反解脚本同时把 `--` 注释改写成 `#`，因此 CSV 头与 `gen-regions.py` 的产出格式完全一致。`regions.sql` 已 `git rm`。
- 新增 `internal/boot/regions.go`：`//go:embed seeddata/regions.csv`，`encoding/csv` 解析前先剥掉 `#` 元数据块（`csvBody`）并跳过列名行；每行做校验（5 列、`level` 1..3、`code`/`parent_code` 为 6 位数字），坏数据在解析期就失败，不会被 `CHAR(6)` 静默截断。`seedRegions` 按 500 行一批（2500 个占位符）生成多行 `INSERT`，两库的冲突子句分别是 `ON DUPLICATE KEY UPDATE code = code` 与 `ON CONFLICT (code) DO NOTHING`；所有批次跑在 `Seed` 的同一个事务里。
- 方言判断收口到 `internal/boot/database.go`：新增 `dialect`、`dialectOf`（识别 `mysql:`/`pgsql:`/`postgres://`）、`currentDialect`（读 `g.DB().GetConfig()` 的 link，回退 `Type`）。`normalizeDSN` 改用 `dialectOf`，此前散在里面的 `HasPrefix("pgsql:")` 只剩这一处。
- `seed.go` 去掉 `regions.sql` 的 embed 与裸 `tx.Exec`，改为 `seedReferenceData` 末尾调用 `seedRegions(ctx, tx)`。
- 测试：`seeddata_test.go` 改读 CSV，仍断言 3347 行、31 个省级、无重复 code，并把父子完整性收紧为「父行存在且层级正好小 1」；新增 `regions_test.go`（元数据与列名行跳过、含逗号名字的引号解析、坏记录拒绝、两方言 SQL 文本、批量参数上限）与 `database_test.go` 的 `TestDialectOf`。

**为什么这么定**

- 一份 CSV 供两库读取，避免两份 3347 行 SQL 漂移（ADR-0017）；冲突子句选「无操作」语义：`code = code` 与 `DO NOTHING` 都不会改写已有行，而 `INSERT IGNORE` 会把截断等错误降级成警告。MySQL 的 `code = code` 连 `ON UPDATE CURRENT_TIMESTAMP` 都不触发，实测三次种子后 `sys_region.updated_at` 未被刷新。
- 批次 500 行 = 2500 个绑定参数，远低于两库 65535 的参数上限，也不必担心 MySQL `max_allowed_packet`；批次共享外层事务，失败即整批回滚，不需要额外补偿逻辑。
- 解析期校验而不是靠数据库约束：`sys_region` 是只读数据，种子出错时给出带记录号的报错比数据库的截断/越界报错更好定位；`level` 越界、`code` 位数不对都会在 `go test` 或首次种子时立刻暴露。
- 方言判断放在 `boot` 是因为 `DATABASE_DSN` 的 scheme 本来就由 `boot.ConfigureDatabase` 解释，新增的 `dialectOf`/`currentDialect` 复用它，业务代码和测试都不再自行 `HasPrefix`。

**证据**

- `gofmt -l app` 无输出；`go build ./...`、`go vet ./...`、`go test ./...`（在 `app/admin`）通过，`internal/boot` 全绿（含 3347 行 CSV 完整性、方言 SQL、批量上限、`dialectOf` 用例）。
- CSV 与生成器一致：由 `regions.csv` 反推回 pca-code.json 形状后跑 `hack/gen-regions.py` 重新生成，与仓库 CSV 逐字节相同（仅 `# Version:` 抓取日期行因系统日期为 2026-12-01 而不同），证明 JSON 输入路径可用。
- 两库各两次 `go run ./cmd/seed`（MySQL 8.0、PostgreSQL 17 全新库 + 各自迁移后）：`sys_dict_type` 1、`sys_dict_item` 2、`sys_rank` 3、`sys_post` 2、`sys_region` 3347（`level=1` 31 行）、管理员 1、`super_admin` 1、Casbin `p` 策略 1；另有 1 行 `g`（管理员↔`super_admin` 绑定），`hack/smoke-compose.sh` 统计的正是该行，故 `casbin_rule` 总数为 2。
- 手工修改不被覆盖：MySQL/PG 都把 `110000` 改成「手工改名」、`P5` 改成「手工职级」后重跑种子，两库均保留改后的值；MySQL 该行 `updated_at` 仍是手工修改时刻。PG 删除 2 行区划（`110101`、`110102`）后重跑，行数补回 3347，验证「只插缺失行」。
- 失败整批回滚：一次性库上给 `sys_region` 增加 `boom NOT NULL` 列让区划批次失败，两库种子都 `exit 1`（MySQL `Error 1364`、PG `not-null constraint`），事后 `sys_dept`/`sys_role`/`sys_permission`/`sys_user`/`sys_dict_type`/`sys_rank`/`sys_region`/`casbin_rule` 全为 0 行。
- 上述容器与一次性库在验证后已删除，仓库内不留脚本或数据残留。

**遗留**

- 踩坑记录（已在代码注释中说明）：GoFrame 的 pgsql 驱动在 model insert 时把主键提示写进 ctx（用于追加 `RETURNING "id"`），而事务对象会缓存它最近看到的 ctx，于是后续裸 `tx.Exec` 也被追加 `RETURNING "id"`，在无 `id` 列的 `sys_region` 上报 `column "id" does not exist`。修法是 `seedRegions` 插入前 `tx = tx.Ctx(ctx)` 重新绑定调用方 ctx；MySQL 无此行为。若将来把区划种子挪到任何 DAO 插入之前，也仍然安全。
- `docs/deployment.md` 仍写 `internal/boot/seeddata/regions.sql`（第 29、32 行），与 `docs/migrations.md` 已改好的 CSV 口径不一致；按票 07 的「`docs/deployment.md` 改为 CSV 路径」一并收口，本票未动文档。
- 集成测试与 Compose 冒烟的区划行数断言留给票 04、05；CSV 的重新生成仍需先自备 `pca-code.json`（口径与 v1.1 相同，仓库不存数据集）。
