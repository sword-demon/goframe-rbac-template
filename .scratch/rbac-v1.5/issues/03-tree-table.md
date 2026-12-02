# 03: 树表——层级、防环与删除保护

**What to build:** 对声明了 `tree` 的规格生成树形模块：`/<route>/tree` 返回嵌套结构，新增 / 修改沿祖先链防环，删除有子节点的行返回 409，数据权限先过滤行再建树。

**Blocked by:** 01.

**Status:** resolved
**Category:** enhancement

- [x] `tree.parentColumn` 自动成为表单字段（树形选择），列表隐藏；根值按列可空性用 0 / NULL。
- [x] `GET /<route>/tree` 返回嵌套 `children`，按排序列再按 id 升序，全量不分页；原分页列表保留。
- [x] 防环失败返回 `VALIDATION_TREE_CYCLE`（422），删除有子节点返回 `RBAC_TREE_HAS_CHILDREN`（409），不级联。
- [x] 数据权限过滤后建树，父节点不可见的子节点提升为根。
- [x] 前端用 `el-table` 的 `tree-props` 渲染，完成新增、编辑、删除。
- [x] golden 覆盖树表 fixture；`tree` 包单测与 admin 集成测试通过。

## Answer

- 运行时（`app/admin/internal/service/tree`）：
  - `Build[V]` 把已按 sort/id 排序的平铺行组装成嵌套结果；父节点为 0 或不在结果集中（被数据权限过滤）的行提升为根。存储在库中的环无法从根到达，不会被递归。
  - `CheckParent` / `CheckChain`：新增时只校验父节点存在；修改时沿新父节点向祖先链走，遇到自身或既有环返回 `VALIDATION_TREE_CYCLE`（422），父节点缺失返回 `REQUEST_VALIDATION_FAILED`。
  - `HasChildren` 供删除保护；所有查询都从 `Model.Clone()` 开始，避免 GoFrame 不安全模型互相污染。
  - 新增业务码：`VALIDATION_TREE_CYCLE`（40004，422）、`RBAC_TREE_HAS_CHILDREN`（30007，409）。
- 渲染（`app/codegen/internal/render`）：
  - `tree.parentColumn` 无论是否在规格字段中声明，都作为仅表单字段输出（`IsTreeParent`），列表隐藏；列为可空时输入用 `*int64`、根值写 `gdb.Raw("NULL")`，否则根值为 0。
  - service 新增 `Tree(ctx) ([]View, error)`：先按 `container.Scope.Apply` 过滤（与 List 同一条路径），全量扫描后 `tree.Build` 建树；`View` 与 API `Item` 增加 `children`。
  - controller 新增 `Tree` handler（沿用 `<module>:list` 权限），`to<GoName>Item` 递归拷贝子节点；api 新增 `TreeReq`/`TreeRes`，路径 `/<route>/tree`。
  - 前端：`el-table` 使用 `row-key="id"` + `tree-props` 渲染，树模块隐藏分页；表单上级字段用 `el-tree-select`（顶级节点 + 当前编辑节点的子树被排除），client 增加 `tree()`。
  - 原分页 `List` 与 `ListQuery` 保持不变。
- 测试与验证：
  - `tree` 单测覆盖组装顺序、孤儿提升、存储环丢弃、正常父链、自环 / 祖先环 / 缺失父节点。
  - render 测试覆盖树产物、可空父列（`*int64` / `NULL`）与数据权限树（Scope.Apply 出现在 Tree 内、先于 Build）；golden `testdata/golden/tree/**` + `testdata/specs/tree.yaml` 覆盖树表 fixture。
  - codegen 集成 `TestTreePipelineMatchesGolden` 在 MySQL 8 / PostgreSQL 17 上校验活表并对比同一 golden。
  - admin 集成 `TestTreeLifecycle` 覆盖建树顺序、嵌套、防环（挂到后代 / 自己）、缺失父节点、删除保护、叶子删除、移回根与分页列表；MySQL 8（117.7s）与 PostgreSQL 17（101.2s）全套通过。
  - `gofmt -l app` 无输出；`go vet ./...`、`go test ./...` 通过；`hack/test-codegen.sh mysql --verify` 生成 demo / rich / aggregate / tree 后 `go build ./...` 与 `vue-tsc --noEmit` 通过。
