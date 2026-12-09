package m3u

import (
	"bufio"
	"strings"
	"testing"
)

func TestDebugParse(t *testing.T) {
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

	t.Logf("Channels: %d", len(result.Channels))
	for i, ch := range result.Channels {
		t.Logf("channel[%d]: Name=%q, GroupID=%d, URL=%q, AltURLs=%v", i, ch.Name, ch.GroupID, ch.URL, ch.AltURLs)
	}

	t.Logf("Groups: %d", len(result.Groups))
	for i, g := range result.Groups {
		t.Logf("group[%d]: Name=%q", i, g.Name)
	}

	t.Logf("Warnings: %v", result.Warnings)
}
