package lyrics

import (
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/lyrics"
)

func TestDebugFind(t *testing.T) {
	l := &lyrics.Lyrics{
		Lines: []lyrics.LyricsLine{
			{Time: 0 * time.Millisecond, Text: "第一行"},
			{Time: 5000 * time.Millisecond, Text: "第二行"},
			{Time: 10000 * time.Millisecond, Text: "第三行"},
			{Time: 15000 * time.Millisecond, Text: "第四行"},
		},
	}

	testCases := []struct {
		input    time.Duration
		expected int
	}{
		{0 * time.Millisecond, 0},
		{4000 * time.Millisecond, 0},
		{5000 * time.Millisecond, 1},
		{9000 * time.Millisecond, 1},
		{10000 * time.Millisecond, 2},
		{14000 * time.Millisecond, 2},
		{15000 * time.Millisecond, 3},
		{20000 * time.Millisecond, -1},
	}

	for _, tc := range testCases {
		idx := l.Find(tc.input)
		t.Logf("Find(%v) = %d, want %d", tc.input, idx, tc.expected)
		if idx != tc.expected {
			t.Errorf("Find(%v) = %d, want %d", tc.input, idx, tc.expected)
		}
	}

	// 手动验证时间值
	t.Logf("Lines[1].Time = %v ns", int64(l.Lines[1].Time))
	t.Logf("5000 * time.Millisecond = %v ns", int64(5000*time.Millisecond))
}
