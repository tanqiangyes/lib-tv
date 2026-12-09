-- 0003: IPTV——频道分组与频道（FR-4，SPEC §3.1）。
CREATE TABLE IF NOT EXISTS channel_groups (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS channels (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id    INTEGER REFERENCES channel_groups(id) ON DELETE SET NULL,
    name        TEXT NOT NULL,
    url         TEXT NOT NULL,
    alt_urls    TEXT,                    -- JSON 数组：备用地址
    logo_url    TEXT,
    is_favorite INTEGER NOT NULL DEFAULT 0,
    source_id   TEXT,                    -- 导入来源标识（文件路径或订阅 URL）
    created_at  TEXT NOT NULL,
    UNIQUE(group_id, name, url)
);
CREATE INDEX IF NOT EXISTS idx_channels_group ON channels(group_id);
CREATE INDEX IF NOT EXISTS idx_channels_name ON channels(name);
CREATE INDEX IF NOT EXISTS idx_channels_favorite ON channels(is_favorite);
