package metadata

import (
	"context"
	"os"

	"github.com/dhowden/tag"
	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

// TagReader 读取音频文件标签（ID3v2、Vorbis、MP4 等）。
type TagReader struct{}

// Read 读取音频文件标签。失败返回 nil（降级处理，不中断扫描）。
func (r *TagReader) Read(ctx context.Context, path string) (*media.Metadata, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	t, err := tag.ReadFrom(f)
	if err != nil {
		return nil, err // 无法解析标签，降级
	}

	md := &media.Metadata{
		Title:  t.Title(),
		Artist: t.Artist(),
		Album:  t.Album(),
	}

	// 提取封面
	if pic := t.Picture(); pic != nil {
		md.CoverData = pic.Data
		md.CoverMime = pic.MIMEType
	}

	return md, nil
}
