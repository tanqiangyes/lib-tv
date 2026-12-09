package media

// Metadata 媒体元数据（技术信息 + 标签 + 封面）。
type Metadata struct {
	// 技术信息（ffprobe 提供）
	VideoCodec   string
	AudioCodec   string
	Width        int
	Height       int
	BitrateKbps  int
	SampleRateHz int
	Duration     float64 // 秒

	// 标签（tag 库提供）
	Title  string
	Artist string
	Album  string

	// 封面
	CoverData []byte // 原始图片数据
	CoverMime string // image/jpeg, image/png 等
}

// HasVideo 是否有视频流。
func (m *Metadata) HasVideo() bool {
	return m.VideoCodec != "" && m.Width > 0 && m.Height > 0
}

// HasAudio 是否有音频流。
func (m *Metadata) HasAudio() bool {
	return m.AudioCodec != ""
}

// HasCover 是否有封面图。
func (m *Metadata) HasCover() bool {
	return len(m.CoverData) > 0
}
