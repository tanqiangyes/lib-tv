package lyrics

import (
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/lyrics"
)

func TestDebugFind2(t *testing.T) {
	l := &lyrics.Lyrics{
		Lines: []lyrics.LyricsLine{
			{Time: 0 * time.Millisecond, Text: "第一行"},
			{Time: 5000 * time.Millisecond, Text: "第二行"},
			{Time: 10000 * time.Millisecond, Text: "第三行"},
			{Time: 15000 * time.Millisecond, Text: "第四行"},
		},
	}

	t.Logf("Lines count: %d", len(l.Lines))
	for i, line := range l.Lines {
		t.Logf("Lines[%d]: Time=%v ns, Text=%q", i, int64(line.Time), line.Text)
	}

	testCases := []struct {
		input    time.Duration
		expected int
	}{
		{5000 * time.Millisecond, 1},
		{9000 * time.Millisecond, 1},
		{10000 * time.Millisecond, 2},
		{15000 * time.Millisecond, 3},
	}

	for _, tc := range testCases {
		idx := l.Find(tc.input)
		t.Logf("Find(%v ns) = %d, want %d", int64(tc.input), idx, tc.expected)
		if idx != tc.expected {
			t.Errorf("Find(%v ns) = %d, want %d", int64(tc.input), idx, tc.expected)
		}
	}
}
