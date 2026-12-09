-- 0001: 基础底座——设置键值存储（FR-28）。
-- 其余业务表随各自功能票以增量迁移文件加入（0002_*、0003_* ...）。
CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
