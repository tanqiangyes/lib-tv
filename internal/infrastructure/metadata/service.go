package metadata

import (
	"context"
	"os"
	"path/filepath"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

// Service 元数据服务（编排 tag 读取、ffprobe 探测、封面缓存）。
type Service struct {
	tagReader  *TagReader
	ffprobe    *FFprobeReader
	coverCache *CoverCache
}

// NewService 创建元数据服务。
func NewService(cacheDir string) *Service {
	return &Service{
		tagReader:  &TagReader{},
		ffprobe:    &FFprobeReader{},
		coverCache: NewCoverCache(cacheDir, 50*1024*1024), // 50MB
	}
}

// Extract 提取媒体元数据（降级策略：tag → ffprobe → 封面缓存）。
func (s *Service) Extract(ctx context.Context, path string) (*media.Metadata, error) {
	md := &media.Metadata{}

	// 1. 尝试读取标签（音频文件）
	if isAudioExt(path) {
		if tagMd, err := s.tagReader.Read(ctx, path); err == nil && tagMd != nil {
			merge(md, tagMd)
		}
	}

	// 2. 尝试 ffprobe 探测（视频/音频）
	if s.ffprobe.Available(ctx) {
		if probeMd, err := s.ffprobe.Probe(ctx, path); err == nil && probeMd != nil {
			merge(md, probeMd)
		}
	}

	// 3. 保存封面到缓存
	if md.HasCover() {
		coverPath, err := s.coverCache.Save(path, md.CoverData, md.CoverMime)
		if err == nil && coverPath != "" {
			// 将封面路径存入 md（调用方负责写入数据库）
			// 这里通过一个临时字段传递，或者返回额外信息
			// 简化：直接返回封面路径
			md.CoverData = []byte(coverPath) // 复用 CoverData 字段存储路径
			md.CoverMime = ""                // 清空 MIME
		}
	}

	return md, nil
}

// ClearCache 清空封面缓存。
func (s *Service) ClearCache() error {
	return s.coverCache.Clear()
}

// FFprobeAvailable 检查 ffprobe 是否可用。
func (s *Service) FFprobeAvailable(ctx context.Context) bool {
	return s.ffprobe.Available(ctx)
}

// GeneratePlaceholder 生成占位封面（基于标题 hash 的渐变色）。
// 返回 SVG 数据（简单实现，无需外部依赖）。
func GeneratePlaceholder(title string) ([]byte, string) {
	// 简单实现：返回一个带标题的 SVG
	// 实际项目可以用更复杂的渐变算法
	svg := `<svg width="300" height="300" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="grad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" style="stop-color:#667eea;stop-opacity:1" />
      <stop offset="100%" style="stop-color:#764ba2;stop-opacity:1" />
    </linearGradient>
  </defs>
  <rect width="300" height="300" fill="url(#grad)"/>
  <text x="150" y="150" font-family="Arial" font-size="24" fill="white" text-anchor="middle" dominant-baseline="middle">` + escapeXML(title) + `</text>
</svg>`
	return []byte(svg), "image/svg+xml"
}

// escapeXML 转义 XML 特殊字符。
func escapeXML(s string) string {
	s = filepath.Base(s) // 只取文件名
	if len(s) > 30 {
		s = s[:30] + "..."
	}
	// 简单转义
	s = replaceAll(s, "&", "&amp;")
	s = replaceAll(s, "<", "&lt;")
	s = replaceAll(s, ">", "&gt;")
	s = replaceAll(s, "\"", "&quot;")
	s = replaceAll(s, "'", "&apos;")
	return s
}

func replaceAll(s, old, new string) string {
	result := ""
	for i := 0; i < len(s); {
		if i+len(old) <= len(s) && s[i:i+len(old)] == old {
			result += new
			i += len(old)
		} else {
			result += string(s[i])
			i++
		}
	}
	return result
}

// SavePlaceholder 保存占位封面到缓存。
func (s *Service) SavePlaceholder(title string) (string, error) {
	data, mime := GeneratePlaceholder(title)
	return s.coverCache.Save("placeholder:"+title, data, mime)
}

// EnsureDir 确保缓存目录存在。
func (s *Service) EnsureDir() error {
	return os.MkdirAll(s.coverCache.cacheDir, 0755)
}
