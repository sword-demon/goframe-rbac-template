# 03: 区划单一 CSV 来源与双方言 upsert

**What to build:** 3347 行行政区划只维护一份内嵌 CSV，种子在两库上按方言 upsert，重复执行不产生重复行、不覆盖手工修改。

**Blocked by:** 01, 02.

**Status:** ready-for-agent

- [ ] `hack/gen-regions.py` 生成 CSV（保留来源、版本、抓取日期文件头），不再生成 MySQL SQL。
- [ ] 种子内嵌 CSV 并在 Go 中解析；MySQL 用 `ON DUPLICATE KEY UPDATE code = code`，PostgreSQL 用 `ON CONFLICT (code) DO NOTHING`。
- [ ] `seeddata_test.go` 改读 CSV，仍断言 3347 行、31 个省级、无重复代码、父子层级完整。
- [ ] 两库各执行两次 `go run ./cmd/seed`，行数稳定：字典类型 1、字典项 2、职级 3、岗位 2、区划 3347、管理员 1、`super_admin` 1、Casbin 策略 1。
- [ ] 手工修改过的行不被重复种子覆盖；种子失败时整批回滚。

## Answer

（实现后补充）
