# SPEC: LibTV — 视频/音频一体化播放器（技术设计）

> 来源 PRD：`tasks/prd-libtv-media-player.md` ｜ 生成日期：2026-12-09 ｜ 分支：`main` ｜ 状态：待评审
>
> 覆盖 PRD 全部用户故事（US-001 ~ US-023）与功能需求（FR-1 ~ FR-30）。

## 1. 概要

### 1.1 本 SPEC 覆盖范围

定义 LibTV v1 的技术架构、领域模型、存储 schema、服务契约、播放引擎集成方案、插件接口契约、i18n 方案、错误处理、测试策略与实施计划。PRD 说明"做什么"，本文说明"怎么做"。

### 1.2 关键设计决策

| # | 决策点 | 选择 | 理由 |
|---|--------|------|------|
| D1 | 播放引擎 | **libmpv**，经 `github.com/gen2brain/go-mpv` 绑定 | 格式覆盖最全；字幕渲染/音频滤镜(EQ)/硬解/音视频输出全部内置；播放状态机与事件模型成熟。ffmpeg 绑定需自建整条渲染管线，成本/风险高数倍；纯 Go 解码已排除 |
| D2 | 绑定模式 | 优先 `nocgo` 标签（purego 动态加载 libmpv-2.dll），cgo 模式兜底 | go-mpv 官方支持两种模式；purego 模式下 `CGO_ENABLED=0`，UI 保持纯 Go 构建链，无需目标平台 C 工具链，只需分发动态库。若 purego 模式存在能力缺口（render API/事件回调），切换 cgo 模式（构建脚本同时支持） |
| D3 | UI | mygo 原生 UI + `github.com/lobehub/lobe-mygo` | PRD 指定；版本以 lobe-mygo `go.mod` 锁定的 mygo 版本为准 |
| D4 | 本地存储 | SQLite，驱动 `modernc.org/sqlite`（纯 Go） | 媒体库搜索/排序/关联查询用 SQL 表达自然；不给项目增加新 cgo 依赖；WAL 模式 |
| D5 | 媒体元数据与封面 | 运行时播放用 libmpv；**扫描期元数据/缩略图用 bundled `ffprobe`/`ffmpeg`（可选组件）** | libmpv 逐文件起实例做元数据太慢；ffprobe 快且信息全。无 ffprobe 时降级：扩展名 + 音频 tag（`dhowden/tag`）提供基础信息，无缩略图 |
| D6 | 音频 tag/封面解析 | `github.com/dhowden/tag`（纯 Go） | 读取 mp3/flac/m4a 内嵌标签与封面图 |
| D7 | 架构 | DDD 四层，依赖单向 | 项目硬性约束（DDD 规范） |
| D8 | 插件形态 | 编译期接口化注册，组合根显式注册 | PRD 决策；无 init() 隐式副作用，依赖图清晰 |
| D9 | i18n | MyGo catalogs，`zh-Hans/en/ja/ko` 四语言包 + 构建期键校验 | PRD 决策；lobe-mygo 组件文案自动跟随 |
| D10 | 构建/分发 | Windows 本地构建 + GitHub Actions 出 macOS/Linux 包 | cgo/purego 动态库无法纯交叉编译分发 |
| D11 | 播放队列归属 | 队列/播放模式逻辑归 application 层 PlaybackService；engine 只管单媒体 | engine 保持无队列状态，职责单一，可测 |
| D12 | 字幕渲染 | 委托 libmpv（`sub-add` + 字幕样式属性） | 不自建字幕渲染器；样式设置映射为 mpv 属性 |

### 1.3 技术栈与版本

| 组件 | 版本/说明 |
|------|-----------|
| Go | ≥ 1.27.3（mygo 要求） |
| mygo | `github.com/egoist/mygo`，版本随 lobe-mygo go.mod 锁定 |
| lobe-mygo | `github.com/lobehub/lobe-mygo`（layout/feedback/overlay/choice/action/field/display/nav/lucide/theme/motion 包） |
| go-mpv | `github.com/gen2brain/go-mpv` v0.4.0，构建标签 `nocgo`（首选）/ cgo（兜底）；libmpv ≥ v0.35（libmpv2 API）｜ ✅ spike 实证：purego 模式可用（SPEC §11.1） |
| SQLite | `modernc.org/sqlite`，WAL |
| tag 解析 | `github.com/dhowden/tag` |
| 全局快捷键/托盘/文件监听 | mygo 桌面 API（global shortcuts、tray、file watch） |

## 2. 架构

### 2.1 系统上下文

```
┌─────────────────────────────── LibTV 桌面应用（单进程） ───────────────────────────────┐
│                                                                                      │
│  interfaces（UI 视图层，纯 Go）                                                        │
│  ┌────────────┬──────────────────────────────────────────────────────┐               │
│  │ SideNav    │  页面：媒体库/视频播放/音频播放/直播源/播放列表/历史/插件/设置 │               │
│  │ Header     │  组件层：封面卡、悬浮控制栏、均衡器组、迷你模式窗            │               │
│  └────────────┴──────────────────────────────────────────────────────┘               │
│        │ 读信号状态（viewmodel） / 写命令（application service）                        │
│  application（应用服务层：用例编排、队列、进度、扫描调度、插件管理）                        │
│        │ 依赖 domain 接口                                                              │
│  domain（实体/值对象/领域服务接口：PlayerEngine、Scanner、Repositories、Plugin 契约）     │
│        ▲ 实现倒置                                                                      │
│  infrastructure（mpv 引擎适配器、SQLite 仓储、目录扫描、ffprobe/tag/lrc/m3u、内置插件）   │
│                                    │                                                  │
│                          libmpv-2.dll（purego dlopen）/ ffprobe.exe（可选）             │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

### 2.2 组件职责

| 组件 | 职责 | 关键约束 |
|------|------|----------|
| `interfaces` | MyGo 视图函数、lobe-mygo 组件组装、viewmodel 信号状态、VideoSurface 视频表面 | 不含业务规则；只读 viewmodel、调 application |
| `application` | 用例编排：Playback（队列/模式/进度/继续播放）、Library（扫描调度/检索）、Playlist、History、IPTV、Plugin、Settings | 依赖 domain 接口，不 import infrastructure |
| `domain` | 实体/值对象/领域事件 + **全部端口接口**（engine、scanner、repo、plugin、lyrics、metadata） | 零外部依赖（除标准库）；错误类型与能力契约在此定义 |
| `infrastructure/engine/mpv` | PlayerEngine 实现：go-mpv 封装、事件泵、属性观察、EQ 滤镜链、字幕加载、VideoSurface(wid) | 每个引擎实例单 goroutine 命令化访问 + 事件 channel |
| `infrastructure/storage/sqlite` | 全部仓储实现 + 嵌入式迁移（go:embed） | prepared statement；事务批量写 |
| `infrastructure/scanner` | 目录遍历 + 增量 diff 算法（详见 5.1） | 后台 worker，进度事件 |
| `infrastructure/metadata` | ffprobe 探测、ffmpeg 缩略图、dhowden/tag、封面缓存 | 可选降级（无 ffprobe） |
| `infrastructure/lyrics`、`infrastructure/iptv/m3u` | lrc/m3u 解析（纯函数） | 无 IO 依赖，便于测试 |
| `infrastructure/plugins` | 内置示例插件实现 | 只依赖 domain/plugin 接口 |
| `cmd/libtv` | 组合根：构造全部依赖、注册内置插件、启动 MyGo App | 唯一知道所有具体类型的地方 |

### 2.3 核心数据流（播放）

```
UI 点击播放 → PlaybackService.Play(mediaID)
  → 组装队列 → Engine.Load(source) → mpv loadfile
  → engine 事件泵(WaitEvent) → PlaybackEvent channel
  → PlaybackService 状态归一(状态机 5.3) + 进度落库(节流 5s)
  → viewmodel signal 更新 → MyGo 视图自动重绘
```

### 2.4 文件结构

```
lib-tv/
├── cmd/libtv/main.go                      # 组合根
├── internal/
│   ├── interfaces/
│   │   ├── app/                           # 主窗口、SideNav、路由、主题应用
│   │   ├── view/
│   │   │   ├── library/                   # US-006/007
│   │   │   ├── playervideo/               # US-008（含 VideoSurface）
│   │   │   ├── playeraudio/               # US-009/012
│   │   │   ├── iptv/                      # US-015
│   │   │   ├── playlist/                  # US-016
│   │   │   ├── history/                   # US-017
│   │   │   ├── plugins/                   # US-019
│   │   │   └── settings/                  # US-003/020
│   │   ├── components/                    # 封面卡、控制栏、均衡器组、空态封装
│   │   └── viewmodel/                     # signal 状态 + 错误 Toast 总线
│   ├── application/
│   │   ├── dto/                           # 出入参 DTO
│   │   └── service/
│   │       ├── playback.go  library.go  playlist.go
│   │       ├── history.go   iptv.go     plugin.go
│   │       └── settings.go  scanjob.go  i18n.go
│   ├── domain/
│   │   ├── media/       # MediaItem/MediaKind/Metadata/Source
│   │   ├── playback/    # Engine 接口/PlaybackState/Event/EqualizerPreset/Capabilities
│   │   ├── playlist/    # Playlist/条目/领域规则
│   │   ├── iptv/        # Channel/ChannelGroup
│   │   ├── history/     # HistoryEntry/ResumePolicy
│   │   ├── plugin/      # Plugin/ContentSource/MetadataProvider/LyricsProvider/Manager 接口
│   │   └── settings/    # Settings/键定义
│   └── infrastructure/
│       ├── engine/mpv/    # adapter.go events.go surface.go equalizer.go
│       ├── storage/sqlite/ # repos + migrations/0001_init.sql
│       ├── scanner/       # diff.go worker.go
│       ├── metadata/      # ffprobe.go tagreader.go covers.go
│       ├── lyrics/        # lrc.go
│       ├── iptv/m3u/      # parser.go
│       └── plugins/sample/ # 示例内容源插件
├── internal/interfaces/locales/           # MyGo catalogs：en/zh-Hans/ja/ko.json + catalog_gen.go（mygo generate 产物，随仓库提交）
├── scripts/check_i18n/main.go             # 构建期四语言键校验（go run ./scripts/check_i18n）
├── docs/plugins.md                        # 插件接口文档（US-018）
├── .github/workflows/build.yml            # CI：macOS/Linux 出包
├── tasks/                                 # PRD/SPEC 文档
└── go.mod
```

## 3. 数据模型

### 3.1 Schema（`infrastructure/storage/sqlite/migrations/0001_init.sql`）

```sql
CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);

CREATE TABLE library_folders (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  path       TEXT NOT NULL UNIQUE,
  kind       TEXT NOT NULL CHECK (kind IN ('video','audio')),
  created_at TEXT NOT NULL
);

CREATE TABLE media_items (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  folder_id      INTEGER REFERENCES library_folders(id) ON DELETE CASCADE, -- 网络流/插件源为 NULL
  kind           TEXT NOT NULL CHECK (kind IN ('video','audio','stream')),
  path           TEXT NOT NULL,        -- 本地绝对路径或 URL
  title          TEXT NOT NULL,
  artist         TEXT, album TEXT,
  duration_ms    INTEGER,
  size_bytes     INTEGER,
  video_codec    TEXT, audio_codec TEXT,
  width INTEGER, height INTEGER,
  bitrate_kbps   INTEGER, sample_rate_hz INTEGER,
  cover_path     TEXT,                -- 缓存后的封面/缩略图路径，NULL=占位
  added_at       TEXT NOT NULL,
  updated_at     TEXT NOT NULL,
  UNIQUE(folder_id, path)
);
CREATE INDEX idx_media_kind  ON media_items(kind);
CREATE INDEX idx_media_title ON media_items(title);
CREATE INDEX idx_media_added ON media_items(added_at DESC);

CREATE TABLE play_progress (
  media_id    INTEGER PRIMARY KEY REFERENCES media_items(id) ON DELETE CASCADE,
  position_ms INTEGER NOT NULL,
  finished    INTEGER NOT NULL DEFAULT 0,
  updated_at  TEXT NOT NULL
);

CREATE TABLE play_history (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  media_id  INTEGER NOT NULL REFERENCES media_items(id) ON DELETE CASCADE,
  played_at TEXT NOT NULL
);
CREATE INDEX idx_history_time ON play_history(played_at DESC);

CREATE TABLE playlists (
  id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL, updated_at TEXT NOT NULL
);
CREATE TABLE playlist_items (
  playlist_id INTEGER NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
  media_id    INTEGER NOT NULL REFERENCES media_items(id) ON DELETE CASCADE,
  position    INTEGER NOT NULL,
  PRIMARY KEY (playlist_id, media_id)
);

CREATE TABLE channel_groups (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE);
CREATE TABLE channels (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  group_id    INTEGER REFERENCES channel_groups(id) ON DELETE SET NULL,
  name        TEXT NOT NULL,
  url         TEXT NOT NULL,
  alt_urls    TEXT,                    -- JSON 数组：同一频道备用源
  logo_url    TEXT,
  is_favorite INTEGER NOT NULL DEFAULT 0,
  source_id   TEXT,                    -- 导入来源标识（文件路径或订阅 URL）
  UNIQUE(group_id, name, url)
);
CREATE INDEX idx_channels_group ON channels(group_id);

CREATE TABLE plugins (
  id TEXT PRIMARY KEY, enabled INTEGER NOT NULL DEFAULT 1, config_json TEXT
);

CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);  -- JSON 值
```

### 3.2 领域实体（节选签名）

```go
// domain/media
type Kind string // "video" | "audio" | "stream"
type MediaItem struct {
    ID int64; Kind Kind; Path, Title string
    Artist, Album *string
    Duration time.Duration; Size int64
    Codec VideoAudioCodec; Resolution dims; BitrateKbps, SampleRateHz int
    CoverPath string; AddedAt, UpdatedAt time.Time
}
type Source struct { URL string; Kind Kind; Headers map[string]string }

// domain/playback
type State string // idle|loading|playing|paused|ended|error
type Engine interface {
    Attach(ctx context.Context, surface VideoSurface) error
    Load(ctx context.Context, src media.Source, startAt time.Duration) error
    Play() error; Pause() error; Toggle() error; Stop() error
    Seek(pos time.Duration) error
    Position() (time.Duration, error); Duration() (time.Duration, error)
    SetVolume(pct int) error; SetMute(m bool) error
    SetSpeed(x float64) error
    SetEqualizer(p EqualizerPreset) error; ClearEqualizer() error
    AddSubtitle(ctx, path string, autoSelect bool) error; ClearSubtitles() error
    Capabilities() Capabilities            // {Equalizer, SubtitleRender, HardwareDecode, Thumbnail}
    Events() <-chan Event                  // 事件泵输出（见 5.3）
    Close() error
}

// domain/plugin
type Descriptor struct { ID, Name, Version, Author string; Kinds []Kind; DescKey string }
type Plugin interface {
    Descriptor() Descriptor
    OnEnable(ctx context.Context) error
    OnDisable(ctx context.Context) error
}
type ContentSource interface {          // Kind = "content_source"
    Plugin
    Search(ctx context.Context, q string, page int) ([]ContentItem, error)
    Resolve(ctx context.Context, itemID string) (media.Source, error)
}
type MetadataProvider interface { Enrich(ctx context.Context, m *media.Metadata) error }
type LyricsProvider   interface { Find(ctx context.Context, q media.TrackQuery) (*lyrics.Lyrics, error) }
```

### 3.3 关系与迁移

- `media_items.folder_id` 允许 NULL（网络流、插件源条目直接入 history/playlist）。
- 迁移器：`go:embed migrations/*.sql`，按 `schema_migrations.version` 顺序执行，单事务每个文件；**仅前进式迁移**。升级前自动复制 `libtv.db → libtv.db.bak`，迁移失败回滚事务并保留 .bak（对应 FR-27/E-DB-010）。

## 4. 服务契约（内部 API）

> 桌面单机应用，无 HTTP API；本节契约即 interfaces 层可调用的全部 application 服务。

### 4.1 服务方法表

| 服务 | 方法（签名简化） | 对应 FR |
|------|------------------|---------|
| `PlaybackService` | `Play(ctx, mediaID)`, `PlayQueue(ctx, queue []int64, start int)`, `Toggle`, `Stop`, `Seek(d)`, `Next`, `Prev`, `SetVolume(int)`, `SetSpeed(float64)`, `SetMode(PlayMode)`, `Subscribe() <-chan playback.Event` | FR-9~13,18 |
| `LibraryService` | `AddFolder(ctx, path, Kind)`, `RemoveFolder(id)`, `Folders()`, `Search(ctx, Query{Keyword,Kind,Sort,Order,Page}) (Page[MediaItem])`, `Detail(id)`, `UpdateTags(ctx, id, TagPatch)` | FR-5~8 |
| `PlaylistService` | `Create(name)`, `Rename(id,name)`, `Delete(id)`, `AddItems(listID, mediaIDs)`, `RemoveItem(listID, mediaID)`, `Reorder(listID, orderedIDs)`, `Items(listID)` | FR-19 |
| `HistoryService` | `Record(ctx, mediaID)`, `Recent(page)`, `ResumePoint(mediaID) (*Resume, error)`, `ClearAll()` | FR-20,21 |
| `IPTVService` | `Import(ctx, src ImportSource) (Stats, error)`, `Groups()`, `Channels(groupID, keyword)`, `ToggleFavorite(chID)`, `Sources(chID)` | FR-4 |
| `PluginService` | `Register(p plugin.Plugin)`, `List()`, `SetEnabled(id, bool)`, `ByKind(kind)` | FR-22,23 |
| `SettingsService` | `Get(key) (json, error)`, `Set(key, value)`, `Typed()`（结构化快照：主题/语言/播放/样式） | FR-26,28 |
| `ScanJob` | `Start(ctx)`, `Cancel()`, `Subscribe() <-chan ScanEvent`（进度/计数/错误） | FR-5 |

### 4.2 设置键（含默认值）

| 键 | 默认 | 说明 |
|----|------|------|
| `appearance.theme` | `"follow"` | follow\|light\|dark |
| `appearance.language` | `"follow"` | follow\|zh-Hans\|en\|ja\|ko |
| `playback.default_speed` | `1.0` | 档位 ∈ 5.2 校验表 |
| `playback.mode` | `"sequential"` | sequential\|loop_one\|loop_all\|shuffle |
| `playback.resume` | `true` | 续播提示开关 |
| `subtitle.style` | `{size:32,color:"#FFFFFF",border:2,offset:0}` | 映射 mpv 属性 |
| `equalizer.preset` | `"flat"` | 见 FR-17 预设 |
| `hotkeys` | 平台默认映射 | FR-29，冲突检测在保存时做 |

### 4.3 错误契约（统一 AppError）

```go
type AppError struct {
    Code      string            // "E-NET-010" 等
    Cause     error             // 底层错误，%w 包装，仅入日志
    MsgKey    string            // i18n 键，如 "libtv.error.net.timeout"
    Params    map[string]any    // 文案插值
    Retryable bool
}
func (e *AppError) Error() string // 返回 MsgKey（UI 层翻译），日志层用 Code+Cause
```

## 5. 业务逻辑

### 5.1 增量扫描算法（FR-5）

```
输入：library_folders 中的目录（kind 隔离扫描）
1. Walk 目录（跳过符号链接与隐藏目录；跳过 LibTV 数据目录）
2. 对每个媒体扩展名文件计算指纹 (path, size, mtime)
3. 与 DB 中该 folder 的现有记录 diff：
   - 新指纹 → INSERT（基础字段，title=文件名去扩展名）
   - size/mtime 变化 → UPDATE + 置 cover_path=NULL（待重建缩略图）
   - DB 有但磁盘无 → DELETE（级联清理 progress/history 引用）
4. 每 500 条一个事务提交；每批发出 ScanEvent{Phase, Done, Total}
5. 扫描完成后启动缩略图 worker 池（4 并发）补 cover_path
错误策略：单文件/单目录失败记录 ScanEvent.Error，不中断整轮
```

### 5.2 校验规则

| 输入 | 规则 |
|------|------|
| 网络流 URL | scheme ∈ {http, https}；非 file://；长度 ≤ 2048 |
| 媒体扩展名 | 视频白名单 FR-1；音频白名单 FR-2（大小写不敏感） |
| 播放列表名 | 非空、去首尾空白后 ≤ 100 字符、库内唯一 |
| 音量 | 0–100 整数；倍速 ∈ {0.25,0.5,0.75,1.0,1.25,1.5,2.0,3.0,4.0} |
| m3u 文件 | ≤ 10MB；`#EXTM3U` 可缺失（宽容解析）；URL scheme 校验同上 |
| 快捷键 | 保存时全表查重，冲突返回 AppError（MsgKey=libtv.error.hotkey.conflict） |

### 5.3 播放状态机（engine 事件 → application 归一）

```
Idle ──Load──▶ Loading ──mpv FileLoaded──▶ Playing ⇄ Paused (mpv Pause/Unpause)
                  │ 超时 30s / EndFile(error)          │
                  ▼                                    ▼
                Error ◀────────── mpv Error ───────────┘
Playing ──EndFile(eof)──▶ [application 队列决策] ──▶ Load 下一条 / Ended
重试策略：网络源 Loading 超时/失败自动重试 1 次（间隔 2s），再失败进 Error 并发 Toast
```

事件类型：`StateChanged / Progress(Position,Duration) / EndOfFile / Error(AppError) / TracksChanged`。Progress 事件由 mpv `time-pos` 观察（250ms 节流）驱动；application 层每 5s、暂停时、切歌前落库 `play_progress`（FR-20）。

### 5.4 关键规则

- **继续播放**（FR-20）：`ResumePoint` 返回条件 `30s < position < duration-10s && !finished`；命中时播放页显示"从 xx:xx 继续/从头播放"双按钮。
- **播放模式**（FR-11）：sequential 顺序前进到队尾即停；loop_all 尾回头；loop_one 单曲重复（engine EOF 后重载同源）；shuffle 用洗牌队列（Fisher-Yates），Next 避免连续重复（队列 ≥2 时）。
- **EQ**（FR-17）：10 段 [31,62,125,250,500,1k,2k,4k,8k,16k]Hz，增益 -12~+12dB；映射 mpv `af` 属性为 lavfi `equalizer` 链；`Capabilities.Equalizer=false` 时 UI 置灰（能力降级显式化）。
- **歌词**（FR-16）：lrc 解析支持多时间戳行与 `[offset:]` 标签；当前行用二分查找；点击行 → `Seek`。
- **IPTV**（FR-4）：按 `group-title` 建组；同组同名同 URL 去重；多源频道首 URL 为主源、其余进 `alt_urls`，播放失败（E-IPTV-010）时 UI 提供"换源"。
- **插件隔离**（FR-22/23）：PluginManager 调用插件方法统一 `context.WithTimeout(10s)` + `defer recover()`；panic → 自动禁用该插件 + Toast（E-PLUGIN-020），主程序不受影响。

### 5.5 边界情况

| 场景 | 处理 |
|------|------|
| 播放中文件被删除/移动 | engine EndFile(error) → E-SRC-010 Toast，播放队列自动尝试下一条 |
| 扫描进行中用户播放 | 互不阻塞（扫描在后台 worker）；扫描删除正在播放的条目时跳过删除、播放结束后再清 |
| 插件在播放中被禁用 | 已入队条目继续播（内容已 Resolve 成 URL）；后续搜索入口即时移除该源 |
| 视频页切到音频页 | PlaybackService 切换 surface：Stop 当前 surface attach，重新 Attach 到目标页 surface，位置不保留（跨类型切换） |
| 迷你模式切换 | 同一 engine 实例重新 Attach 到迷你窗 surface，播放不中断（FR-30） |
| 重复添加同一目录 | `path UNIQUE` 幂等返回已存在记录 |
| 系统休眠唤醒 | mpv 属性自动恢复；Progress 落库节流器防跳变 |

## 6. 错误处理

### 6.1 错误分类

| Code | 条件 | MsgKey（四语言） | 用户动作 |
|------|------|------------------|----------|
| E-ENGINE-010 | libmpv 加载/初始化失败 | `libtv.error.engine.init` | 检查动态库 → Result 页 |
| E-ENGINE-020 | 格式/损坏文件不可播 | `libtv.error.engine.unsupported` | 跳过/下一条 |
| E-SRC-010 | 本地文件缺失/被占用 | `libtv.error.src.missing` | 重新扫描 |
| E-NET-010 | 流加载超时（30s） | `libtv.error.net.timeout` | 自动重试×1 → 手动重试 |
| E-NET-020 | HLS 解析失败 | `libtv.error.net.hls` | 检查 URL |
| E-IPTV-010 | 频道不可达 | `libtv.error.iptv.dead` | 换源/下一频道 |
| E-SCAN-010 | 目录不可读 | `libtv.error.scan.folder` | 检查权限/移除目录 |
| E-DB-010 | 迁移/打开 DB 失败 | `libtv.error.db.migrate` | Result 页 + 恢复引导 |
| E-PLUGIN-010 | 插件返回错误 | `libtv.error.plugin.fail` | 忽略/禁用 |
| E-PLUGIN-020 | 插件 panic（已 recover） | `libtv.error.plugin.crash` | 自动禁用 |
| E-HOTKEY-010 | 快捷键冲突 | `libtv.error.hotkey.conflict` | 修改绑定 |

### 6.2 失败模式与降级

- 无 `ffprobe/ffmpeg` → `Capabilities.Metadata` 降级：详情页隐藏技术信息，封面墙用"内嵌 tag 封面 or 渐变占位"（占位色由标题 hash 选 lobe 色板）。
- purego 加载 libmpv 失败（缺 dll）→ 启动时 E-ENGINE-010 Result 页，给出动态库路径说明。
- DB 打不开 → 只读模式拒绝写操作并提示，不崩溃。

## 7. 安全

- 单用户桌面应用，无认证体系。
- **SQL**：全部 prepared statement，禁止字符串拼 SQL（Code Review 第 2 轮检查项）。
- **URL**：网络流仅 http/https；m3u 导入内容逐条校验；拒绝 `file://`/`data:`。
- **路径**：媒体库目录用户自选；扫描跳过符号链接（防环）；导入文件 ≤ 10MB。
- **插件边界**：接口隔离 + 10s 超时 + recover；插件无文件系统/网络之外的全局能力承诺，文档明示插件方对内容合规负责（PRD 非目标）。
- **数据**：无敏感数据收集、无遥测；库文件与缓存都在用户数据目录。

## 8. 性能

| 指标 | 目标 | 手段 |
|------|------|------|
| 冷启动 | ≤ 2s | 引擎懒初始化（首次播放才 Attach）；扫描/缩略图后台化；DB WAL |
| 1 万条媒体库滚动 | ≥ 60fps | MyGo 虚拟化列表；封面 LRU 缓存 500 张（≈50MB 上限）；分页 200/页 |
| 扫描 1 万文件 | ≤ 5min | 4 worker 并发 ffprobe（可选）；diff 算法 O(n)；批量事务 |
| 常规播放内存 | ≤ 300MB | 缓存上限化；mpv 单实例复用 |
| 进度/设置写放大 | — | Progress 5s 节流；settings 内存快照 + 变更写库 |

## 9. 测试策略

### 9.1 分层

| 层 | 内容 | 方式 |
|----|------|------|
| 单元 | lrc/m3u 解析、队列模式算法（4 模式×边界）、续播规则、增量 diff、AppError 映射、设置存取、PluginManager（正常/超时/panic）、i18n 键校验、URL/扩展名校验 | 纯函数 + 内存 SQLite；`go test ./...` |
| 集成 | SQLite 迁移升级、scanner 对临时目录真实增删改、engine 适配器播 testdata 样例（构建标签 `integration`，无 libmpv 环境 `t.Skip`） | `go test -tags integration ./...` |
| 覆盖率 | 本次改动代码 ≥ 80%（`go test ./... -cover` 统计）；`internal/interfaces` 视图组装与 `engine/mpv` 的 cgo/purego 薄层人工验证并在覆盖率报告中说明排除理由 | CI 输出报告 |

### 9.2 验收映射（关键项）

| PRD | 测试 |
|------|------|
| US-005 | scanner diff 单测（新增/修改/删除/重复/非法目录）+ 集成测试 |
| US-010 | 播放模式算法表驱动单测（含队列尾、单曲、shuffle 防重复） |
| US-012 | lrc 解析（多时间戳/offset/畸形行容错）单测 |
| US-015 | m3u 解析（EXTINF 属性/去重/畸形行/10MB 限制）单测 |
| US-016/017 | 播放列表排序持久化、续播条件边界（29s/30s/finished）单测 |
| US-018 | PluginManager 注册/启停/超时/panic 隔离单测 |
| US-003 | `scripts/check_i18n.go` 进 CI：四语言键集一致 |
| US-008/009/022 | 运行 `go run ./cmd/libtv` 人工验收（视觉/控制栏/迷你模式不中断） |
| FR 全量 | 见 PRD 验收标准逐条核对（三轮独立文档核对：文档条目 \| 实现位置 \| 状态 \| 处理动作） |

## 10. 实施计划

### 10.1 阶段与依赖（commit 节奏：每子任务一 commit 到 main）

| 阶段 | 内容 | US | 依赖 |
|------|------|----|------|
| P0 基线 | 仓库/DID 分层骨架、主题、i18n 框架、主框架、**mpv surface spike**（wid 嵌入验证 + go-mpv purego 模式验证） | US-001~004 | — |
| P1 存储与域 | SQLite 迁移/仓储、领域实体、设置服务 | US-020 部分 | P0 |
| P2 引擎与播放 | mpv 适配器、视频页、音频页、控制增强 | US-008~010 | P0 spike 通过 |
| P3 媒体库 | 扫描、浏览页、详情/元数据 | US-005~007 | P1 |
| P4 播放增强 | 字幕、歌词、EQ | US-011~013 | P2, P3 |
| P5 网络与直播 | 网络流播放、IPTV 导入管理 | US-014,015 | P2 |
| P6 列表与历史 | 播放列表、历史/续播 | US-016,017 | P3 |
| P7 插件 | 插件接口/管理器、示例插件、插件页、docs/plugins.md | US-018,019 | P2 |
| P8 收尾 | 设置中心完整、全局快捷键、迷你模式、统一反馈 | US-020~023 | 全部 |

### 10.2 风险与缓解

| 风险 | 影响 | 缓解 |
|------|------|------|
| ~~MyGo 原生窗口句柄/视频表面嵌入能力未知~~（✅ 已消除，2026-12-09 spike 通过） | — | 结论：`NativeHandle()` + mpv `wid` 子窗口方案可行且 purego 动态加载可用，详见 §11.1；#010/#029 据此实现 |
| go-mpv purego 模式缺口（render/事件） | 中 | 构建脚本双模式可切；缺则回 cgo 模式（Windows 本地有 MSVC/MinGW 工具链即可） |
| libmpv/ffprobe 分发合规与体积 | 低 | 动态链接 LGPL + LICENSE 随附 + 关于页声明；ffprobe 为可选降级组件 |
| lobe-mygo/mygo 版本演进快（141 open issues） | 中 | go.mod 精确锁版本；UI 层组件薄封装（components 包）隔离上游变更 |
| modernc sqlite 大库性能 | 低 | 1 万行级 LIKE+索引足够；预留 FTS5 升级路径 |

### 10.3 假设

- lobe-mygo go.mod 锁定的 mygo 版本其 i18n catalogs 支持 en/zh-Hans/ja/ko 四语言（README 确认组件文案含 en+zh-Hans；ja/ko 为业务文案自备，组件文案 ja/ko 若缺失回退英文，构建校验允许白名单豁免上游键）。
- 迷你模式用 MyGo 多窗口（`NewWindow`）实现。
- Windows 10+ 为最低支持版本；libmpv-2.dll 从 mpv 官方 Windows 构建获取。

## 11. 遗留开放点

1. ~~视频表面嵌入实现路径~~（✅ P0 spike 已决，2026-12-09）：`mygo.Window.NativeHandle()` 返回 HWND（SPIKE 证据：0x1b1180）；mpv `wid` option 于 `Initialize` 前设置即可将画面渲染为 MyGo 窗口内子窗口；**purego 路线验证通过**（`CGO_ENABLED=0` + `-tags nocgo` 动态加载 libmpv-2.dll，事件管线 start-file→file-loaded→video-reconfig→playback-restart 正常，无 cgo）。结论：采用 **NativeHandle + wid 子窗口** 方案（#010/#029 据此实现）；注意 go-mpv v0.4.0 nocgo 模式下 dll 缺失会在包 init panic，分发必须附带 libmpv-2.dll（`third_party/mpv/`，gitignore）。go-mpv 事件 EventID 为字符串，适配器需映射到 domain 事件。
2. mpv `af` 均衡器链在 purego 模式下的属性写入验证（P2 顺带确认）。
3. CI（macOS/Linux）安装 libmpv 的具体方式（brew/mpv 官方构建），P0 期间搭建 workflow 骨架验证。
