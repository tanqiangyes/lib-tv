package m3u

import (
	"bufio"
	"strings"
	"testing"
)

func TestParseBasic(t *testing.T) {
	content := `#EXTM3U
#EXTINF:-1 tvg-name="频道1" tvg-logo="http://logo.com/1.png" group-title="新闻",频道1
http://stream1.com/1
#EXTINF:-1 tvg-name="频道2" group-title="体育",频道2
http://stream2.com/2
#EXTINF:-1 tvg-name="频道3",频道3
http://stream3.com/3
http://stream3.com/3-alt
`

	p := &Parser{}
	result, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)), "test.m3u")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证频道数
	if len(result.Channels) != 3 {
		t.Fatalf("channels = %d, want 3", len(result.Channels))
	}

	// 验证分组
	if len(result.Groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(result.Groups))
	}

	// 验证频道属性
	if result.Channels[0].Name != "频道1" {
		t.Errorf("channels[0].Name = %q, want 频道1", result.Channels[0].Name)
	}
	if result.Channels[0].LogoURL != "http://logo.com/1.png" {
		t.Errorf("channels[0].LogoURL = %q, want http://logo.com/1.png", result.Channels[0].LogoURL)
	}
	if result.Channels[0].URL != "http://stream1.com/1" {
		t.Errorf("channels[0].URL = %q, want http://stream1.com/1", result.Channels[0].URL)
	}

	// 验证多源
	if result.Channels[2].URL != "http://stream3.com/3" {
		t.Errorf("channels[2].URL = %q, want http://stream3.com/3", result.Channels[2].URL)
	}
	if len(result.Channels[2].AltURLs) != 1 {
		t.Errorf("channels[2].AltURLs = %d, want 1", len(result.Channels[2].AltURLs))
	}
	if result.Channels[2].AltURLs[0] != "http://stream3.com/3-alt" {
		t.Errorf("channels[2].AltURLs[0] = %q, want http://stream3.com/3-alt", result.Channels[2].AltURLs[0])
	}
}

func TestParseDedup(t *testing.T) {
	content := `#EXTINF:-1 tvg-name="频道1",频道1
http://stream1.com/1
#EXTINF:-1 tvg-name="频道1",频道1
http://stream1.com/1
#EXTINF:-1 tvg-name="频道1",频道1
http://stream1.com/2
`

	p := &Parser{}
	result, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)), "test.m3u")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证去重：同组同名同 URL 只保留第一个
	if len(result.Channels) != 2 {
		t.Fatalf("channels = %d, want 2 (dedup)", len(result.Channels))
	}
}

func TestParseMalformed(t *testing.T) {
	content := `#EXTM3U
#EXTINF:-1,频道1
http://invalid-url
#EXTINF:-1 tvg-name="频道2",频道2
#EXTINF:-1 tvg-name="频道3",频道3
http://stream3.com/3
`

	p := &Parser{}
	result, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)), "test.m3u")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证畸形行跳过：无效 URL 和缺少 URL 的频道
	if len(result.Channels) != 1 {
		t.Fatalf("channels = %d, want 1 (malformed skipped)", len(result.Channels))
	}

	// 验证告警
	if len(result.Warnings) == 0 {
		t.Errorf("warnings = %d, want > 0", len(result.Warnings))
	}
}

func TestParseNoEXTM3U(t *testing.T) {
	content := `#EXTINF:-1 tvg-name="频道1",频道1
http://stream1.com/1
#EXTINF:-1 tvg-name="频道2",频道2
http://stream2.com/2
`

	p := &Parser{}
	result, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)), "test.m3u")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证无 EXTM3U 头部也能解析（宽容）
	if len(result.Channels) != 2 {
		t.Fatalf("channels = %d, want 2 (no EXTM3U header)", len(result.Channels))
	}
}
