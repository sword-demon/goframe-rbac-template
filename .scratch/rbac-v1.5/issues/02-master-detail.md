# 02: 主子表——聚合 CRUD 与级联删除

**What to build:** 对声明了 `details` 的规格生成一个聚合模块：主表 + 1–3 张子表，表单页签内编辑子表，create / update 在一个事务里按 id diff 保存，删除主表级联删除子表；子表没有独立路由、菜单与权限码。

**Blocked by:** 01.

**Status:** ready-for-agent
**Category:** enhancement

- [ ] 生成物含主表 api / controller / service、子表 service 与类型、视图页签；`gofmt`、`go build ./app/admin/...`、`vue-tsc --noEmit` 通过。
- [ ] create / update 在事务内按 id diff：有 id 更新、无 id 插入、缺失删除（有 `deleted_at` 则软删）；子表校验失败整单回滚。
- [ ] 子表脱敏字段为空时保留原值，与单表 update 一致。
- [ ] 删除主表同事务级联删除子表；一次保存写一条主表审计，detail 记录各子表增 / 改 / 删数量。
- [ ] 子表外键列在表单与列表隐藏并自动填值；页签顺序与 `details` 一致；子表有 `sort` 按它排序，否则按 id。
- [ ] golden 覆盖主子表 fixture（主表 + 2 个子表、软删、时间戳）；`aggregate` 单测与 admin 集成测试通过。
