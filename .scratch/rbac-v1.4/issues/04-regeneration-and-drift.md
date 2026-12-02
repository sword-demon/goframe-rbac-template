# 04: 重生成、漂移与模板覆盖

**What to build:** 规格与生成代码可以安全演进：第二次生成不改任何文件；`--force` 只覆盖生成器拥有的文件；表结构变化时 `validate` 报告漂移，`init --refresh` 合并新列并保留用户设置，删列需显式确认；覆盖目录中的同名模板改变输出。

**Blocked by:** 02.

**Status:** resolved
**Category:** enhancement

- [x] 未改规格时第二次生成是 no-op；`--dry-run` 不写文件。
- [x] 手改过 service 或视图后重生成不被吞；`--force` 只覆盖生成器拥有的文件。
- [x] 表新增列后 `validate` 报告漂移，`generate` 拒绝；`--refresh` 合并新列并保留已有字段设置。
- [x] 表删列不会被静默移除，必须显式确认。
- [x] 覆盖目录中的同名模板生效，且不需要改生成器代码。
- [x] 缺 `id` 主键、未知类型、非法路由分别给出可读错误。

## Answer

- `spec/drift.go`：`Compare` 报告规格与活表的列差（隐藏列与 `dept_id`/`created_by` 基础设施列除外）；`Merge` 保留头部选择与所有已有字段设置，按表顺序追加新列，表已删列默认保留、仅 `dropRemoved` 时删除。
- `spec/validate.go`：`Problem.Drift` 标记漂移，`HasFatal` 只把非漂移错误视为致命；新增列与已删列都产生 `drift` 级可读信息。
- `generate`：致命错误一律拒绝；仅漂移时无 `--force` 拒绝写入并提示 `init --refresh`，`--force` 打印警告继续。写入前按字节比较，内容相同进 `Unchanged` 不落盘，第二次生成因此是 no-op。
- `render.FilesWithOverrides`：`app/codegen/overrides/*.tmpl` 与内置模板同名即替换，目录不存在时忽略。
- CLI：`init --refresh --module <m>`（表名从规格读取）、`--drop-columns`（必须配 `--refresh`）、`--dry-run`；`generate --force` 帮助文本说明跳过漂移。

单元测试：`spec/drift_test.go`（Compare/Merge/保留设置/删列确认）、`validate_test.go`（漂移与致命错误区分、缺 id 主键可读错误）、`generate_test.go`（第二次生成 no-op、漂移拒绝与 `--force` 放行、覆盖模板生效）。

MySQL 8 端到端（容器 `rbac-v11-gen`，库 `goframe_rbac`，表 `sys_drift_demo`）：

1. `init` 生成规格，手改 `route: /custom-drift`、`label: 标题`。
2. `ALTER TABLE ... ADD COLUMN phone` → `validate` 输出 `drift phone: 表新增列 phone 未被规格覆盖；运行 init --refresh 合并`，退出码 1；`generate` 同样拒绝且未写任何文件。
3. `init --refresh --module driftdemo` 输出 `add   phone`，合并后 `route`、`label` 均保留，`validate` 输出 `规格有效`。
4. `ALTER TABLE ... DROP COLUMN remark` → `validate` 报 `字段 remark 不在表 ... 中`；`--refresh` 输出 `keep  remark（表已删列；确认后加 --drop-columns）` 且规格未丢字段；`--refresh --drop-columns` 输出 `drop  remark` 并移除字段。
5. `generate` 首次写入 6 个文件并编译通过；第二次全部 `skip`（脚手架一次）或内容相同跳过，`生成完成`。
6. 手改 service 后加 `--force`：service 与 api 被重写；`app/codegen/overrides/api.go.tmpl` 生效，生成的 api 首行为覆盖模板内容，其余模板正常渲染。

清理：临时表、生成的 demo 模块文件、覆盖目录与规格均已删除。
