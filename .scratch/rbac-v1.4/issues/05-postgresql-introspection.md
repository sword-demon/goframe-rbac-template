# 05: PostgreSQL 反查与双库生成

**What to build:** 同一个生成器在 PostgreSQL 17 上完成反查与生成，类型映射与 MySQL 一致；测试体按 `TEST_DATABASE_DSN` 选方言，不为某一方言 fork。

**Blocked by:** 02.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] 在 PostgreSQL 17 上对两个 fixture 执行 `init` / `generate`，产物与 MySQL 一致（除方言无关的元数据）。
- [ ] 同一套测试体在 MySQL 与 PostgreSQL 各跑一次均通过。
- [ ] 未知类型在两个方言上给出同样的警告，不因方言不同而静默映射。
