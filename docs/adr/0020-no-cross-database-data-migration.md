# 不提供 MySQL 到 PostgreSQL 的数据迁移

v1.2 的 PostgreSQL 支持面向新建或空库部署。现有 MySQL 部署在 v1.2 原地升级：迁移文件移入方言子目录不改变版本号，`schema_migrations` 记录继续有效。跨库搬数据与每个 fork 的数据模型、停机窗口和校验口径强相关，通用 dump→转换脚本难以维护，还会随 schema 漂移；需要迁移的 fork 自行处理。该边界写入 v1.2 规格的 Out of Scope。
