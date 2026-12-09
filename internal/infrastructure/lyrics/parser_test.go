package lyrics

import (
	"bufio"
	"strings"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/lyrics"
)

func TestParseBasic(t *testing.T) {
	content := `[ti:测试歌曲]
[ar:测试歌手]
[al:测试专辑]
[00:00.00]第一行歌词
[00:05.50]第二行歌词
[00:10.00]第三行歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证元数据
	if l.Meta["ti"] != "测试歌曲" {
		t.Errorf("ti = %q, want 测试歌曲", l.Meta["ti"])
	}
	if l.Meta["ar"] != "测试歌手" {
		t.Errorf("ar = %q, want 测试歌手", l.Meta["ar"])
	}
	if l.Meta["al"] != "测试专辑" {
		t.Errorf("al = %q, want 测试专辑", l.Meta["al"])
	}

	// 验证歌词行
	if len(l.Lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(l.Lines))
	}

	// 验证时间排序
	if l.Lines[0].Time != 0*time.Millisecond {
		t.Errorf("line[0].Time = %v, want 0", l.Lines[0].Time)
	}
	if l.Lines[1].Time != 5500*time.Millisecond {
		t.Errorf("line[1].Time = %v, want 5500ms", l.Lines[1].Time)
	}
	if l.Lines[2].Time != 10000*time.Millisecond {
		t.Errorf("line[2].Time = %v, want 10000ms", l.Lines[2].Time)
	}

	// 验证文本
	if l.Lines[0].Text != "第一行歌词" {
		t.Errorf("line[0].Text = %q, want 第一行歌词", l.Lines[0].Text)
	}
}

func TestParseOffset(t *testing.T) {
	content := `[offset:+500]
[00:00.00]第一行歌词
[00:05.00]第二行歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证偏移应用
	if l.Lines[0].Time != 500*time.Millisecond {
		t.Errorf("line[0].Time = %v, want 500ms (offset +500)", l.Lines[0].Time)
	}
	if l.Lines[1].Time != 5500*time.Millisecond {
		t.Errorf("line[1].Time = %v, want 5500ms (offset +500)", l.Lines[1].Time)
	}
}

func TestParseNegativeOffset(t *testing.T) {
	content := `[offset:-500]
[00:00.00]第一行歌词
[00:05.00]第二行歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证负偏移应用
	if l.Lines[0].Time != -500*time.Millisecond {
		t.Errorf("line[0].Time = %v, want -500ms (offset -500)", l.Lines[0].Time)
	}
	if l.Lines[1].Time != 4500*time.Millisecond {
		t.Errorf("line[1].Time = %v, want 4500ms (offset -500)", l.Lines[1].Time)
	}
}

func TestParseMultiTimestamp(t *testing.T) {
	content := `[00:00.00][00:05.00]同一歌词两个时间戳
[00:10.00]正常歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证多时间戳行
	if len(l.Lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(l.Lines))
	}

	// 验证两个时间戳都有相同的文本
	if l.Lines[0].Text != "同一歌词两个时间戳" {
		t.Errorf("line[0].Text = %q, want 同一歌词两个时间戳", l.Lines[0].Text)
	}
	if l.Lines[1].Text != "同一歌词两个时间戳" {
		t.Errorf("line[1].Text = %q, want 同一歌词两个时间戳", l.Lines[1].Text)
	}
	if l.Lines[0].Time != 0*time.Millisecond {
		t.Errorf("line[0].Time = %v, want 0", l.Lines[0].Time)
	}
	if l.Lines[1].Time != 5000*time.Millisecond {
		t.Errorf("line[1].Time = %v, want 5000ms", l.Lines[1].Time)
	}
}

func TestParseMalformedLines(t *testing.T) {
	content := `[00:00.00]正常歌词
[invalid]畸形行1
[00:XX.00]畸形行2
[00:05.00]正常歌词`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证畸形行被跳过
	if len(l.Lines) != 2 {
		t.Fatalf("lines = %d, want 2 (malformed lines skipped)", len(l.Lines))
	}
	if l.Lines[0].Text != "正常歌词" {
		t.Errorf("line[0].Text = %q, want 正常歌词", l.Lines[0].Text)
	}
	if l.Lines[1].Text != "正常歌词" {
		t.Errorf("line[1].Text = %q, want 正常歌词", l.Lines[1].Text)
	}
}

func TestFind(t *testing.T) {
	l := &lyrics.Lyrics{
		Lines: []lyrics.LyricsLine{
			{Time: 0 * time.Millisecond, Text: "第一行"},
			{Time: 5000 * time.Millisecond, Text: "第二行"},
			{Time: 10000 * time.Millisecond, Text: "第三行"},
			{Time: 15000 * time.Millisecond, Text: "第四行"},
		},
	}

	// 测试二分查找
	if idx := l.Find(0 * time.Millisecond); idx != 0 {
		t.Errorf("Find(0) = %d, want 0", idx)
	}
	if idx := l.Find(4000 * time.Millisecond); idx != 0 {
		t.Errorf("Find(4000) = %d, want 0", idx)
	}
	if idx := l.Find(5000 * time.Millisecond); idx != 1 {
		t.Errorf("Find(5000) = %d, want 1", idx)
	}
	if idx := l.Find(9000 * time.Millisecond); idx != 1 {
		t.Errorf("Find(9000) = %d, want 1", idx)
	}
	if idx := l.Find(10000 * time.Millisecond); idx != 2 {
		t.Errorf("Find(10000) = %d, want 2", idx)
	}
	if idx := l.Find(14000 * time.Millisecond); idx != 2 {
		t.Errorf("Find(14000) = %d, want 2", idx)
	}
	if idx := l.Find(15000 * time.Millisecond); idx != 3 {
		t.Errorf("Find(15000) = %d, want 3", idx)
	}
	if idx := l.Find(20000 * time.Millisecond); idx != -1 {
		t.Errorf("Find(20000) = %d, want -1 (out of range)", idx)
	}
}

func TestParseEmptyLines(t *testing.T) {
	content := `[00:00.00]
[00:05.00]正常歌词
[00:10.00]   `

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证空行被跳过
	if len(l.Lines) != 1 {
		t.Fatalf("lines = %d, want 1 (empty lines skipped)", len(l.Lines))
	}
	if l.Lines[0].Text != "正常歌词" {
		t.Errorf("line[0].Text = %q, want 正常歌词", l.Lines[0].Text)
	}
}

func TestParseThreeDigitMilliseconds(t *testing.T) {
	content := `[00:00.123]第一行
[00:05.456]第二行`

	p := &Parser{}
	l, err := p.ParseReader(bufio.NewScanner(strings.NewReader(content)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// 验证 3 位毫秒解析
	if l.Lines[0].Time != 123*time.Millisecond {
		t.Errorf("line[0].Time = %v, want 123ms", l.Lines[0].Time)
	}
	if l.Lines[1].Time != 5456*time.Millisecond {
		t.Errorf("line[1].Time = %v, want 5456ms", l.Lines[1].Time)
	}
}
