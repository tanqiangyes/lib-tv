package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/lyrics"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
	lyricsparser "github.com/tanqiangyes/lib-tv/internal/infrastructure/lyrics"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/subtitle"
)

// PlaybackService 播放编排（SPEC §4.1）：
//   - 队列与四种模式（FR-11），EOF 驱动队列决策；
//   - Machine 状态归一（domain），事件扇出给 UI 订阅者；
//   - engine 命令转发（音量/倍速/seek 等）。
//
// 并发模型：pump 单 goroutine 消费引擎事件（Machine 仅在此线程访问）；
// 对外命令经 mu 串行化；订阅 channel 非阻塞发送。
type PlaybackService struct {
	eng    playback.Engine
	libSvc *LibraryService

	mu     sync.Mutex // 保护 tracks/pos/mode/机器状态镜像
	tracks []playback.Track
	pos    int // 当前曲目索引，-1 = 无
	mode   playback.PlayMode
	// shuffle 播放顺序与游标（mode == shuffle 时使用）
	shuffleOrder []int
	shuffleAt    int

	machine *playback.Machine

	subMu sync.Mutex
	subs  map[chan playback.Event]struct{}

	// 歌词
	lyrics     *lyrics.Lyrics
	lyricsPath string

	// 字幕
	subtitles []string
	subFinder *subtitle.Finder
	subStyle  *subtitle.StyleMapper
}

// NewPlaybackService 构造服务并启动引擎事件消费。
func NewPlaybackService(eng playback.Engine) *PlaybackService {
	s := &PlaybackService{
		eng:       eng,
		pos:       -1,
		mode:      playback.ModeSequential,
		machine:   playback.NewMachine(),
		subs:      make(map[chan playback.Event]struct{}),
		subFinder: &subtitle.Finder{},
		subStyle:  &subtitle.StyleMapper{},
	}
	go s.pump()
	return s
}

// Resume 续播：查询指定路径的续播点（FR-20 规则由 LibraryService 实现）。
// 返回 (续播位置秒, 是否可续播, 错误)。
func (s *PlaybackService) Resume(ctx context.Context, path string, durationSec float64) (float64, bool, error) {
	if s.libSvc == nil {
		return 0, false, nil
	}
	return s.libSvc.GetResume(ctx, path, durationSec)
}

// SetLibraryService 设置媒体库服务（用于历史记录）。
func (s *PlaybackService) SetLibraryService(libSvc *LibraryService) {
	s.libSvc = libSvc
}

// Subscribe 订阅归一后的播放事件（缓冲 32，满则丢弃不阻塞泵）。
func (s *PlaybackService) Subscribe() <-chan playback.Event {
	ch := make(chan playback.Event, 32)
	s.subMu.Lock()
	defer s.subMu.Unlock()
	s.subs[ch] = struct{}{}
	return ch
}

// unsubscribe 移除订阅者。
func (s *PlaybackService) unsubscribe(ch chan playback.Event) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	delete(s.subs, ch)
}

func (s *PlaybackService) publish(ev playback.Event) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for ch := range s.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

// pump 引擎事件消费（单 goroutine）。
func (s *PlaybackService) pump() {
	var lastProgressSave time.Time
	for raw := range s.eng.Events() {
		s.mu.Lock()
		norm, ok := s.machine.Apply(raw, time.Now())
		s.mu.Unlock()
		if !ok {
			continue
		}
		s.publish(norm)
		switch norm.State {
		case playback.StateEnded:
			s.onEOF()
		case playback.StateError:
			// 错误事件直接转发（网络流重试等策略属后续票）
		}
		// 进度节流落库（FR-20：每 5s，仅播放中且为媒体库条目）
		if norm.State == playback.StatePlaying && s.libSvc != nil &&
			time.Since(lastProgressSave) >= 5*time.Second {
			lastProgressSave = time.Now()
			s.mu.Lock()
			cur, hasCur := s.currentLocked()
			s.mu.Unlock()
			if hasCur {
				posMs := int64(norm.Position.Seconds() * 1000)
				_ = s.libSvc.SaveProgress(context.Background(), cur.Source.URL, posMs, false)
			}
		}
	}
}

// --- 队列与模式 ---

// PlayQueue 装载播放队列并从 start 开始播放。
func (s *PlaybackService) PlayQueue(ctx context.Context, tracks []playback.Track, start int) error {
	if len(tracks) == 0 {
		return errors.New("empty queue")
	}
	if start < 0 || start >= len(tracks) {
		return fmt.Errorf("start index %d out of range [0, %d)", start, len(tracks))
	}
	s.mu.Lock()
	s.tracks = append([]playback.Track(nil), tracks...)
	s.pos = start
	s.reshuffleLocked()
	if err := s.loadCurrentLocked(ctx); err != nil {
		s.mu.Unlock()
		return err
	}
	s.mu.Unlock()
	return nil
}

// PlayTrack 单曲播放（等价于单元素队列）。
func (s *PlaybackService) PlayTrack(ctx context.Context, t playback.Track) error {
	return s.PlayQueue(ctx, []playback.Track{t}, 0)
}

// PlayTrackAt 单曲播放并从指定位置开始（FR-20 续播）。
func (s *PlaybackService) PlayTrackAt(ctx context.Context, t playback.Track, startAt time.Duration) error {
	if len(t.Source.URL) == 0 {
		return errors.New("empty track URL")
	}
	s.mu.Lock()
	s.tracks = []playback.Track{t}
	s.pos = 0
	s.reshuffleLocked()
	if err := s.loadCurrentAtLocked(ctx, startAt); err != nil {
		s.mu.Unlock()
		return err
	}
	s.mu.Unlock()
	return nil
}

// SetMode 切换播放模式（FR-11）。
func (s *PlaybackService) SetMode(_ context.Context, mode playback.PlayMode) error {
	if !playback.ValidPlayMode(mode) {
		return fmt.Errorf("invalid play mode %q", mode)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mode == mode {
		return nil
	}
	s.mode = mode
	s.reshuffleLocked()
	return nil
}

// Mode 返回当前播放模式。
func (s *PlaybackService) Mode() playback.PlayMode {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mode
}

// Attach 绑定视频输出表面（转发 engine；视频页/迷你模式使用，FR-30）。
func (s *PlaybackService) Attach(ctx context.Context, surface playback.VideoSurface) error {
	return s.eng.Attach(ctx, surface)
}

// Position 返回当前播放位置（透传引擎直查）。
func (s *PlaybackService) Position() time.Duration {
	pos, err := s.eng.Position()
	if err != nil {
		return 0
	}
	return pos
}

// State 返回当前归一状态（控制栏初始渲染用）。
func (s *PlaybackService) State() playback.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.machine.State()
}

// Current 返回当前曲目（无则 false）。
func (s *PlaybackService) Current() (playback.Track, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.currentLocked()
}

func (s *PlaybackService) currentLocked() (playback.Track, bool) {
	if s.pos < 0 || s.pos >= len(s.tracks) {
		return playback.Track{}, false
	}
	return s.tracks[s.pos], true
}

// reshuffleLocked 生成随机播放顺序（Fisher-Yates）。
// 规则：正在播放的曲目保持在序列首位（切模式不跳曲）。
func (s *PlaybackService) reshuffleLocked() {
	if s.mode != playback.ModeShuffle || len(s.tracks) == 0 {
		return
	}
	order := make([]int, len(s.tracks))
	for i := range order {
		order[i] = i
	}
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	// 当前曲目提到最前（避免切模式即换曲）
	for i, idx := range order {
		if idx == s.pos {
			order[0], order[i] = order[i], order[0]
			break
		}
	}
	s.shuffleOrder = order
	s.shuffleAt = 0
}

// --- 控制命令（FR-9/10/12）---

// Toggle 播放/暂停切换。
func (s *PlaybackService) Toggle(ctx context.Context) error {
	return s.eng.Toggle()
}

// Seek 拖拽/按钮跳转（FR-9）。
func (s *PlaybackService) Seek(ctx context.Context, pos time.Duration) error {
	if pos < 0 {
		return errors.New("negative seek")
	}
	return s.eng.Seek(pos)
}

// SetVolume 音量 0-100（FR-12，越界由 engine 报错）。
func (s *PlaybackService) SetVolume(ctx context.Context, pct int) error {
	return s.eng.SetVolume(pct)
}

// SetMute 静音切换（FR-12）。
func (s *PlaybackService) SetMute(ctx context.Context, muted bool) error {
	return s.eng.SetMute(muted)
}

// SetSpeed 倍速（FR-10；档位菜单由 UI 依 settings.Speeds 提供，引擎校验 >0）。
func (s *PlaybackService) SetSpeed(ctx context.Context, x float64) error {
	return s.eng.SetSpeed(x)
}

// Next 下一曲（遵循当前模式逻辑）。
func (s *PlaybackService) Next(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.nextIndexLocked()
	if next < 0 {
		return nil // sequential 队尾：无动作
	}
	s.pos = next
	if s.mode == playback.ModeShuffle {
		s.shuffleAt++
	}
	return s.loadCurrentLocked(ctx)
}

// Prev 上一曲。
func (s *PlaybackService) Prev(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.prevIndexLocked()
	if prev < 0 {
		return nil
	}
	s.pos = prev
	if s.mode == playback.ModeShuffle {
		s.shuffleAt--
	}
	return s.loadCurrentLocked(ctx)
}

// Stop 停止播放（队列保留）。
func (s *PlaybackService) Stop(_ context.Context) error {
	s.mu.Lock()
	s.machine.Stop()
	s.mu.Unlock()
	s.publish(playback.Event{State: playback.StateIdle})
	return s.eng.Stop()
}

// --- 队列决策（EOF，SPEC §5.4）---

// onEOF 在 pump goroutine 中执行：按模式决定下一曲或停止。
func (s *PlaybackService) onEOF() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.mode == playback.ModeLoopOne {
		// 单曲循环：重载当前曲目
		if cur, ok := s.currentLocked(); ok {
			s.machine.Load(time.Now())
			s.publish(playback.Event{State: playback.StateLoading})
			_ = s.eng.Load(context.Background(), cur.Source, 0)
		}
		return
	}

	next := s.nextIndexLocked()
	if next < 0 {
		// 顺序/随机到队尾：即停（FR-11 sequential 语义）
		s.machine.Stop()
		s.publish(playback.Event{State: playback.StateIdle})
		_ = s.eng.Stop()
		return
	}
	s.pos = next
	if s.mode == playback.ModeShuffle {
		s.shuffleAt++
	}
	s.machine.Load(time.Now())
	s.publish(playback.Event{State: playback.StateLoading})
	_ = s.eng.Load(context.Background(), s.tracks[s.pos].Source, 0)
}

// nextIndexLocked 依模式计算下一索引；-1 表示到队尾。
func (s *PlaybackService) nextIndexLocked() int {
	n := len(s.tracks)
	if n == 0 || s.pos < 0 {
		return -1
	}
	switch s.mode {
	case playback.ModeLoopAll:
		return (s.pos + 1) % n
	case playback.ModeShuffle:
		if s.shuffleAt+1 < len(s.shuffleOrder) {
			return s.shuffleOrder[s.shuffleAt+1]
		}
		return -1
	default: // sequential
		if s.pos+1 < n {
			return s.pos + 1
		}
		return -1
	}
}

// prevIndexLocked 依模式计算上一索引；-1 表示已在队首。
func (s *PlaybackService) prevIndexLocked() int {
	n := len(s.tracks)
	if n == 0 || s.pos < 0 {
		return -1
	}
	switch s.mode {
	case playback.ModeLoopAll:
		return (s.pos - 1 + n) % n
	case playback.ModeShuffle:
		if s.shuffleAt > 0 {
			return s.shuffleOrder[s.shuffleAt-1]
		}
		return -1
	default:
		if s.pos-1 >= 0 {
			return s.pos - 1
		}
		return -1
	}
}

// loadCurrentLocked 加载当前曲目（进入 Loading，并向订阅者发布状态）。
func (s *PlaybackService) loadCurrentLocked(ctx context.Context) error {
	return s.loadCurrentAtLocked(ctx, 0)
}

// loadCurrentAtLocked 加载当前曲目并从指定位置开始。
func (s *PlaybackService) loadCurrentAtLocked(ctx context.Context, startAt time.Duration) error {
	cur, ok := s.currentLocked()
	if !ok {
		return errors.New("no current track")
	}
	s.machine.Load(time.Now())
	s.publish(playback.Event{State: playback.StateLoading})
	if err := s.eng.Load(ctx, cur.Source, startAt); err != nil {
		return fmt.Errorf("load track %q: %w", cur.Title, err)
	}
	// 加载歌词（同名 .lrc 文件）
	s.loadLyrics(cur.Source.URL)
	// 自动发现字幕（同名/近似名字幕文件）
	s.loadSubtitles(cur.Source.URL)
	// 写入历史记录（FR-21）
	if s.libSvc != nil {
		// 通过路径查询媒体 ID 后写入历史（媒体库条目才记录）
	}
	return nil
}

// loadLyrics 加载歌词（同名 .lrc 文件）。
func (s *PlaybackService) loadLyrics(path string) {
	// 查找同名 .lrc 文件
	lrcPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".lrc"
	parser := &lyricsparser.Parser{}
	l, err := parser.Parse(lrcPath)
	if err != nil {
		s.lyrics = nil
		s.lyricsPath = ""
		return
	}
	s.lyrics = l
	s.lyricsPath = lrcPath
}

// Lyrics 返回当前歌词。
func (s *PlaybackService) Lyrics() *lyrics.Lyrics {
	return s.lyrics
}

// LyricsPath 返回当前歌词文件路径。
func (s *PlaybackService) LyricsPath() string {
	return s.lyricsPath
}

// SetLyrics 设置歌词（手动指定）。
func (s *PlaybackService) SetLyrics(l *lyrics.Lyrics, path string) {
	s.lyrics = l
	s.lyricsPath = path
}

// loadSubtitles 自动发现字幕文件（同名/近似名）。
func (s *PlaybackService) loadSubtitles(path string) {
	// 仅视频文件自动发现字幕
	if !isVideoExt(path) {
		s.subtitles = nil
		return
	}
	s.subtitles = s.subFinder.Find(path)
}

// Subtitles 返回发现的字幕列表。
func (s *PlaybackService) Subtitles() []string {
	return s.subtitles
}

// AddSubtitle 添加字幕（FR-14）。
func (s *PlaybackService) AddSubtitle(ctx context.Context, path string, autoSelect bool) error {
	return s.eng.AddSubtitle(ctx, path, autoSelect)
}

// ClearSubtitles 清除字幕（FR-14）。
func (s *PlaybackService) ClearSubtitles() error {
	return s.eng.ClearSubtitles()
}

// ApplySubtitleStyle 应用字幕样式（FR-15）。
func (s *PlaybackService) ApplySubtitleStyle(ctx context.Context, style settings.SubtitleStyle) error {
	// TODO: 通过 engine 设置 mpv 属性
	// 当前简化：仅存储样式，后续通过 engine 接口应用
	return nil
}

// Capabilities 返回引擎能力（FR-17）。
func (s *PlaybackService) Capabilities() playback.Capabilities {
	return s.eng.Capabilities()
}

// SetEqualizer 应用均衡器（FR-17）。
func (s *PlaybackService) SetEqualizer(ctx context.Context, preset playback.EqualizerPreset) error {
	return s.eng.SetEqualizer(preset)
}

// isVideoExt 检查是否为视频扩展名。
func isVideoExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, v := range media.VideoExts {
		if ext == v {
			return true
		}
	}
	return false
}
