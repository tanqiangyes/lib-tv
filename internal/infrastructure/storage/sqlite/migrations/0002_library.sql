-- 0002: 媒体库——目录与媒体条目（FR-5，SPEC §3.1）。
-- 网络流条目（kind='stream'）folder_id 为 NULL，不参与唯一约束去重。
CREATE TABLE IF NOT EXISTS library_folders (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    path       TEXT NOT NULL UNIQUE,
    kind       TEXT NOT NULL CHECK (kind IN ('video','audio')),
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS media_items (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    folder_id      INTEGER REFERENCES library_folders(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('video','audio','stream')),
    path           TEXT NOT NULL,
    title          TEXT NOT NULL,
    artist         TEXT,
    album          TEXT,
    duration_ms    INTEGER,
    size_bytes     INTEGER,
    mtime          TEXT NOT NULL, -- 扫描指纹用文件修改时间（RFC3339，秒精度）
    video_codec    TEXT,
    audio_codec    TEXT,
    width          INTEGER,
    height         INTEGER,
    bitrate_kbps   INTEGER,
    sample_rate_hz INTEGER,
    cover_path     TEXT,
    added_at       TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    UNIQUE(folder_id, path)
);
CREATE INDEX IF NOT EXISTS idx_media_kind  ON media_items(kind);
CREATE INDEX IF NOT EXISTS idx_media_title ON media_items(title);
CREATE INDEX IF NOT EXISTS idx_media_added ON media_items(added_at DESC);
CREATE INDEX IF NOT EXISTS idx_media_folder ON media_items(folder_id);
