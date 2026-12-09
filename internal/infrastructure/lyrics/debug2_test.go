package lyrics

import (
	"bufio"
	"strings"
	"testing"
)

func TestDebugOffset2(t *testing.T) {
	content := `[offset:+500]
[00:00.00]第一行歌词
[00:05.00]第二行歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	t.Logf("Meta: %+v", l.Meta)
	for i, line := range l.Lines {
		t.Logf("line[%d]: Time=%v, Text=%q", i, line.Time, line.Text)
	}

	// 手动计算期望的时间
	expected0 := 500000000  // 500ms in ns
	expected1 := 5500000000 // 5500ms in ns

	t.Logf("expected0: %d ns", expected0)
	t.Logf("expected1: %d ns", expected1)

	if int64(l.Lines[0].Time) != int64(expected0) {
		t.Errorf("line[0].Time = %d ns, want %d ns", int64(l.Lines[0].Time), int64(expected0))
	}
	if int64(l.Lines[1].Time) != int64(expected1) {
		t.Errorf("line[1].Time = %d ns, want %d ns", int64(l.Lines[1].Time), int64(expected1))
	}
}
