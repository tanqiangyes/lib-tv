package lyrics

import (
	"bufio"
	"strings"
	"testing"
	"time"
)

func TestDebugOffset(t *testing.T) {
	content := `[offset:+500]
[00:00.00]第一行歌词
[00:05.00]第二行歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	t.Logf("Lines count: %d", len(l.Lines))
	for i, line := range l.Lines {
		t.Logf("line[%d]: Time=%v (%v ns), Text=%q", i, line.Time, int64(line.Time), line.Text)
	}

	// 手动计算期望的时间
	expected0 := time.Duration(500) * time.Millisecond
	expected1 := time.Duration(5500) * time.Millisecond

	t.Logf("expected0: %v (%v ns)", expected0, int64(expected0))
	t.Logf("expected1: %v (%v ns)", expected1, int64(expected1))
}
