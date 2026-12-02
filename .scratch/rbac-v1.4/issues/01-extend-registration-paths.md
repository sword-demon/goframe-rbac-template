# 01: 生成模块的注册路径（预改造）

**What to build:** 在不动现有模块行为的前提下，把「新模块如何接入」从七处共享文件改成扩展点：控制器经注册包绑定、种子经追加列表执行、数据权限经收集点登记、前端视图经 glob 解析并保留旧 catalog 兜底。完成后用一个测试 fixture 证明：新路径能注册路由、能写菜单、能解析视图；现有模块与菜单行为不变。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 现有 admin 集成套件与前端测试全绿，现有菜单、视图、权限行为不变。
- [x] 一个测试 fixture 经新注册路径绑定路由、写菜单/权限种子、解析前端视图，均可观察。
- [x] 同一 fixture 移除后，旧路径仍工作；旧 catalog 作为兜底。
- [x] `go build ./...`、`go vet ./...`、`go test ./...`、`npm run check` 通过。

## Answer

- 后端四个扩展点，生成文件只从 `init` 注册、不改共享文件：
  - `internal/controller/generated`：`Register(...)` 收集控制器，`cmd.NewServer()` 在 `/api/v1` 组内调用 `generated.Bind(group)`；空注册表是 no-op。
  - `internal/boot/seed_hooks.go`：`RegisterSeeder(func(ctx, tx) error)` 收集种子，`seedBaseline` 在既有 actions 之后、参考数据之前按序执行，首个错误回滚整个种子事务。文件名避开生成器占用的 `generated_<module>.go`。
  - `internal/service/scope`：`registerScope` 登记数据范围描述符（重复登记返回错误），`Apply` 经 `lookupScope` 读取；生成的 init 遇到重复登记即 panic，启动期暴露冲突。
  - 前端 `componentForMenu`：静态 catalog 优先，`import.meta.glob('../views/system/*/index.vue')` 兜底。glob 收窄到生成模块约定目录，登录页、个人中心、错误页、对话框不会进入可安装白名单。
- 未授权深链：`generatedComponentForPath('/system/<module>')` 把生成模块的菜单路径映射到约定视图，`guard.ts` 在路由未安装时返回 `/403` 而不是落到 404。
- fixture 证据：
  - 集成测试 `TestGeneratedControllerIsBoundAtInit`：测试包 `init` 注册 `codegenFixtureController`，`TestMain` 启动的真实服务器绑定 `/api/v1/codegen-fixture/ping`，管理员会话请求返回 200 与 `pong`。
  - 集成测试 `TestGeneratedSeederWritesMenuAndPermission`：`boot.RegisterSeeder` 注册的种子在 `boot.Seed` 事务内写入 `codegen:fixture` 菜单行与其 `codegen:fixture:list` 权限行，重复 seed 不重复插入，结束后清理。
  - 前端 `catalog.test.ts` / `guard.test.ts` / `dynamic.test.ts`：生成视图键可解析、生成路径未安装时 403、动态路由为生成菜单建出 `system/codegen-fixture` 路由。
- 旧路径兜底：静态 catalog 测试仍通过；`TestBindWithoutControllersIsNoop` 证明无生成模块时路由绑定不变；集成套件原有菜单、视图、权限用例全绿。
- 推迟到 02：`rbac.ts` / `types.ts` 采用「每个模块生成自己的客户端文件」而不是改共享文件，因此本票不预改；`container.go` 经核对不需要扩展点。

### 验证

- `gofmt -l app` 无输出；`go build ./...`、`go vet ./...`、`go test ./...` 通过。
- MySQL 8 集成套件（`make test-integration`，含迁移与种子幂等检查）：`ok ... 83.122s`，两个新 fixture 用例 PASS。
- PostgreSQL 17 集成套件（`make test-integration-pg`）：`ok ... 72.716s`，同一组 fixture 用例 PASS。
- `go vet -tags integration ./app/admin/integration` 通过。
- `npm run check`（`vue-tsc` + dependency-cruiser）通过；`npm test` 14 个文件 / 65 个用例通过。
