package m3u

import (
	"bufio"
	"strings"
	"testing"
)

func TestDebugMalformed(t *testing.T) {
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

	t.Logf("Channels: %d", len(result.Channels))
	for i, ch := range result.Channels {
		t.Logf("channel[%d]: Name=%q, URL=%q, Valid=%v", i, ch.Name, ch.URL, ch.Valid())
	}

	t.Logf("Warnings: %v", result.Warnings)
}
