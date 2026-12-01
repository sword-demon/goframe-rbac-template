# 生成模块通过扩展点注册，不修改共享文件

新模块本应落在 7 处共享文件（`cmd.go`、`container.go`、`seed.go`、`scope.go`、`rbac.ts`、`types.ts`、`catalog.ts`）；为了让生成器只写新文件，v1.4 一次性改造出扩展点：Go 侧用 init 注册表（路由注册包、seed 追加列表、scope 收集点），前端用 `import.meta.glob` 自动发现视图，旧 `catalog` 保留为兜底。区域标记（`// codegen:begin/end`）被拒绝：它让每次生成都写入共享文件，标记区间内的手改会在下次生成被吞掉，多分支还会在同一区间冲突。
