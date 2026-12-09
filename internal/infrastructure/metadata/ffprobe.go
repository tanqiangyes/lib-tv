package metadata

import (
	"context"
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

// FFprobeReader 调用 ffprobe 获取媒体技术信息（视频/音频编码、分辨率、码率等）。
// 如果 ffprobe 不可用，返回 nil（降级处理）。
type FFprobeReader struct {
	// FFprobePath ffprobe 可执行文件路径（空则使用 PATH 中的 ffprobe）
	FFprobePath string
}

// ffprobeOutput ffprobe JSON 输出结构。
type ffprobeOutput struct {
	Streams []struct {
		CodecType  string `json:"codec_type"`
		CodecName  string `json:"codec_name"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		BitRate    string `json:"bit_rate"`
		SampleRate string `json:"sample_rate"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
		BitRate  string `json:"bit_rate"`
	} `json:"format"`
}

// Probe 探测媒体文件技术信息。
func (r *FFprobeReader) Probe(ctx context.Context, path string) (*media.Metadata, error) {
	exe := r.FFprobePath
	if exe == "" {
		exe = "ffprobe"
	}

	cmd := exec.CommandContext(ctx, exe,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	)

	out, err := cmd.Output()
	if err != nil {
		return nil, err // ffprobe 不可用或失败，降级
	}

	var probe ffprobeOutput
	if err := json.Unmarshal(out, &probe); err != nil {
		return nil, err
	}

	md := &media.Metadata{}

	// 解析流信息
	for _, stream := range probe.Streams {
		switch stream.CodecType {
		case "video":
			md.VideoCodec = stream.CodecName
			md.Width = stream.Width
			md.Height = stream.Height
			if br, err := strconv.Atoi(stream.BitRate); err == nil {
				md.BitrateKbps = br / 1000
			}
		case "audio":
			md.AudioCodec = stream.CodecName
			if sr, err := strconv.Atoi(stream.SampleRate); err == nil {
				md.SampleRateHz = sr
			}
		}
	}

	// 解析时长
	if dur, err := strconv.ParseFloat(probe.Format.Duration, 64); err == nil {
		md.Duration = dur
	}

	// 总码率（如果流中没有）
	if md.BitrateKbps == 0 {
		if br, err := strconv.Atoi(probe.Format.BitRate); err == nil {
			md.BitrateKbps = br / 1000
		}
	}

	return md, nil
}

// Available 检查 ffprobe 是否可用。
func (r *FFprobeReader) Available(ctx context.Context) bool {
	exe := r.FFprobePath
	if exe == "" {
		exe = "ffprobe"
	}
	_, err := exec.LookPath(exe)
	return err == nil
}

// merge 合并两个 Metadata（非零字段覆盖）。
func merge(dst, src *media.Metadata) {
	if src == nil {
		return
	}
	if dst.VideoCodec == "" {
		dst.VideoCodec = src.VideoCodec
	}
	if dst.AudioCodec == "" {
		dst.AudioCodec = src.AudioCodec
	}
	if dst.Width == 0 {
		dst.Width = src.Width
	}
	if dst.Height == 0 {
		dst.Height = src.Height
	}
	if dst.BitrateKbps == 0 {
		dst.BitrateKbps = src.BitrateKbps
	}
	if dst.SampleRateHz == 0 {
		dst.SampleRateHz = src.SampleRateHz
	}
	if dst.Duration == 0 {
		dst.Duration = src.Duration
	}
	if dst.Title == "" {
		dst.Title = src.Title
	}
	if dst.Artist == "" {
		dst.Artist = src.Artist
	}
	if dst.Album == "" {
		dst.Album = src.Album
	}
	if len(dst.CoverData) == 0 {
		dst.CoverData = src.CoverData
		dst.CoverMime = src.CoverMime
	}
}

// isVideoExt 判断是否为视频扩展名。
func isVideoExt(path string) bool {
	ext := strings.ToLower(path)
	for _, v := range []string{".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm"} {
		if strings.HasSuffix(ext, v) {
			return true
		}
	}
	return false
}

// isAudioExt 判断是否为音频扩展名。
func isAudioExt(path string) bool {
	ext := strings.ToLower(path)
	for _, v := range []string{".mp3", ".flac", ".wav", ".aac", ".ogg", ".m4a", ".wma"} {
		if strings.HasSuffix(ext, v) {
			return true
		}
	}
	return false
}
