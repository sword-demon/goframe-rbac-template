# 01: 规格 v2、运行时包骨架与数据权限修复

**What to build:** 让生成器读得懂 v2 规格并拒绝非法状态，同时把 v1.4 的数据权限创建侧缺口补上；为后续四张票建好共享运行时包骨架。本票不产出任何新能力的完整切片。

**Blocked by:** None (v1.4 合并后即可开始).

**Status:** ready-for-agent
**Category:** enhancement

- [ ] `spec.Spec` 支持 `details` / `tree` / `batchField` / `import` / `export`；v1 规格的产物逐字节不变。
- [ ] v1 规格出现新键时 `validate` 报错、`generate` 拒绝，不静默忽略。
- [ ] `validate` 覆盖组合矩阵、`parentColumn` / `foreignKey` 存在性、子表占用、`batchField` 类型与 label 唯一。
- [ ] `init --refresh` 能从 `details[].table` 推断 `fields`，并保留用户已设值。
- [ ] `dataScope: dept` 模块缺少部门表单字段时 `validate` 报错。
- [ ] create 写 `created_by`，`dept_id` 校验在操作者数据范围内；update 不改这两列；admin 集成测试覆盖 DEPT / SELF / ALL。
- [ ] 新增 `aggregate` / `tree` / `sheet` / `batch` 四个包的骨架（包文档 + 可编译占位 API），不改变现有模块行为。
- [ ] `gofmt -l app` 无输出、`go vet ./...`、`go test ./...` 通过。
