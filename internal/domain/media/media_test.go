package media

import "testing"

func TestSourceValid(t *testing.T) {
	cases := []struct {
		name string
		src  Source
		want bool
	}{
		{"empty url", Source{URL: "", Kind: KindVideo}, false},
		{"bad kind", Source{URL: "C:\\a.mp4", Kind: "disc"}, false},
		{"local video", Source{URL: `C:\a.mp4`, Kind: KindVideo}, true},
		{"local audio", Source{URL: "C:\\a.flac", Kind: KindAudio}, true},
		{"hls stream", Source{URL: "http://example.com/live.m3u8", Kind: KindStream}, true},
	}
	for _, c := range cases {
		if got := c.src.Valid(); got != c.want {
			t.Errorf("%s: Valid() = %v, want %v", c.name, got, c.want)
		}
	}
}
