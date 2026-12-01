# 05: 行政区划只读树

**What to build:** 模板内置省、市、区县三级行政区划数据，登录用户可以按父级代码懒加载子级并查看区划详情；数据由幂等种子维护，管理控制台只读，不提供增删改。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 新迁移创建 `sys_region`（6 位 code 主键、parent_code、name、level、sort），提供可用 `down`。
- [x] 区划数据文件随模板提供，来源与版本记录在文件头；省级与市级代码右补零到 6 位。
- [x] 种子按 code 插入缺失行，不覆盖已存在行；连续执行两次无重复、无覆盖。
- [x] `GET /regions?parentCode=` 返回直接子级，省略时返回省级；非法 parentCode 返回空数组。
- [x] `GET /regions/{code}` 返回单个区划；不存在返回 `404`。
- [x] 区划不提供创建、更新、删除接口；相应路由不存在。
- [x] 查询需要 `region:list`；种子新增行政区划菜单与权限，重复执行幂等。
- [x] 区划数据归一化与父子关系有单元测试；HTTP 集成测试覆盖三级查询、默认省级、非法父级与只读。
- [x] 前端新增只读行政区划页面，支持逐级展开并展示代码、名称、层级。

## Answer

- 迁移 `000006_region`（up/down）创建 `sys_region`，6 位 code 为主键。
- `hack/gen-regions.py` 生成内嵌种子 `internal/boot/seeddata/regions.sql`：3347 行、31 省，省/市代码右补零到 6 位，跳过 9 位街道码，文件头记录来源与版本，仅插入不覆盖。
- 服务 `internal/service/region` 提供 Children（空/`000000` 返回省级，非法父级返回空数组）与 Get；无写接口。
- API `GET /regions?parentCode=`、`GET /regions/{code}`，需 `region:list`；前端 `RegionList.vue` 懒加载只读树。
- 验证：`TestRegionsAreReadOnlyAndSeeded` 覆盖三级链、默认省级、非法父级、404、写路由 404；`seeddata_test.go` 校验种子完整性。
