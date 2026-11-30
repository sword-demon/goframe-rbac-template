# PostgreSQL 与 MySQL 同级支持

PostgreSQL 17 与 MySQL 8 并列为模板的**受支持数据库**，能力对等：同一套 API、迁移、种子与测试门槛。同一个二进制同时编译 `mysql` 与 `pgsql` 驱动，运行时由 `DATABASE_DSN` 的 scheme（`mysql:` / `pgsql:`）选择方言；MySQL 仍是默认配置与 Compose 基线。未采用按 build tag 拆分 MySQL/PG 两个镜像（发布与文档成本翻倍），也未采用「PG 尽力兼容」的低标准（方言差异会漏进业务代码）。
