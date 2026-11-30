# PostgreSQL 适配延后到 v1.2

v1.1 仍是 MySQL 8 单数据库模板，PostgreSQL 作为独立的 v1.2 工作项。现有结构迁移、种子 SQL、集成测试与 Compose 全部绑定 MySQL 方言（反引号、`ENGINE`、`AUTO_INCREMENT`、`ON UPDATE CURRENT_TIMESTAMP`），同时支持两种数据库需要双套迁移、双库集成测试和两套部署验证，工作量接近 v1.1 四个业务模块之和。把 PG 与业务模块混在同一交付里会放大范围与验证成本；先以四项业务模块稳定 v1.1，再以独立迭代引入驱动、迁移方言与双库测试。该决策不改变数据库访问层继续使用 GoFrame ORM 的约定。
