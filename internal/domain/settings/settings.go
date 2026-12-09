// Package settings 定义设置域：键、默认值、类型化快照与持久化端口。
//
// 依赖规则：本包只依赖标准库；仓储实现位于 infrastructure/storage/sqlite。
package settings

import "context"

// 设置键（SPEC §4.2）。
const (
	KeyTheme           = "appearance.theme"
	KeyLanguage        = "appearance.language"
	KeyDefaultSpeed    = "playback.default_speed"
	KeyPlayMode        = "playback.mode"
	KeyResume          = "playback.resume"
	KeySubtitleStyle   = "subtitle.style"
	KeyEqualizerPreset = "equalizer.preset"
	KeyHotkeys         = "hotkeys"
)

// 合法值域。
var (
	Themes    = []string{"follow", "light", "dark"}
	Languages = []string{"follow", "zh-Hans", "en", "ja", "ko"}
	PlayModes = []string{"sequential", "loop_one", "loop_all", "shuffle"}
	Speeds    = []float64{0.25, 0.5, 0.75, 1.0, 1.25, 1.5, 2.0, 3.0, 4.0}
	Presets   = []string{"flat", "pop", "rock", "classical", "jazz", "vocal", "bass_boost"}
)

// SubtitleStyle 字幕样式，JSON 序列化存储于 subtitle.style（FR-15）。
type SubtitleStyle struct {
	Size   int    `json:"size"`
	Color  string `json:"color"`
	Border int    `json:"border"`
	Offset int    `json:"offset"`
}

// DefaultSubtitleStyle 返回字幕样式默认值。
func DefaultSubtitleStyle() SubtitleStyle {
	return SubtitleStyle{Size: 32, Color: "#FFFFFF", Border: 2}
}

// Settings 是全部设置项的类型化快照（内存缓存，变更即写库）。
type Settings struct {
	Theme           string
	Language        string
	DefaultSpeed    float64
	PlayMode        string
	ResumeEnabled   bool
	SubtitleStyle   SubtitleStyle
	EqualizerPreset string
	HotkeysJSON     string
}

// Default 返回默认设置（SPEC §4.2 默认值列）。
func Default() Settings {
	return Settings{
		Theme:           "follow",
		Language:        "follow",
		DefaultSpeed:    1.0,
		PlayMode:        "sequential",
		ResumeEnabled:   true,
		SubtitleStyle:   DefaultSubtitleStyle(),
		EqualizerPreset: "flat",
		HotkeysJSON:     "",
	}
}

// Repository 是设置持久化端口（infrastructure 实现，键值存储）。
type Repository interface {
	// All 返回全部已存储的键值（不含默认值）。
	All(ctx context.Context) (map[string]string, error)
	// Put 写入（upsert）一个键值。
	Put(ctx context.Context, key, value string) error
}

// 值域校验。
func ValidTheme(v string) bool    { return contains(Themes, v) }
func ValidLanguage(v string) bool { return contains(Languages, v) }
func ValidPlayMode(v string) bool { return contains(PlayModes, v) }
func ValidPreset(v string) bool   { return contains(Presets, v) }
func ValidSpeed(v float64) bool   { return containsFloat(Speeds, v) }

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func containsFloat(list []float64, v float64) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}
