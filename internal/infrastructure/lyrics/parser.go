// Package lyrics 提供 lrc 歌词解析器。
package lyrics

import (
	"bufio"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/lyrics"
)

// lrc 行格式正则：[mm:ss.xx] 或 [mm:ss.xxx]
var (
	timeRe   = regexp.MustCompile(`\[(\d{2}):(\d{2})(?:\.(\d{2,3}))?\]`)
	metaRe   = regexp.MustCompile(`^\[([a-z]+):([^\]]*)\]$`)
	offsetRe = regexp.MustCompile(`^\[offset:([+-]?\d+)\]$`)
)

// Parser lrc 歌词解析器。
type Parser struct{}

// Parse 解析 lrc 文件。
func (p *Parser) Parse(path string) (*lyrics.Lyrics, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return p.ParseReader(bufio.NewScanner(f))
}

// ParseReader 从 Reader 解析 lrc 内容。
func (p *Parser) ParseReader(scanner *bufio.Scanner) (*lyrics.Lyrics, error) {
	l := &lyrics.Lyrics{
		Lines: []lyrics.LyricsLine{},
		Meta:  make(map[string]string),
	}

	offset := int64(0) // 全局偏移（毫秒）

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// 解析全局偏移（必须先于元数据标签处理）
		if offsetRe.MatchString(line) {
			matches := offsetRe.FindStringSubmatch(line)
			if len(matches) == 2 {
				if val, err := strconv.ParseInt(matches[1], 10, 64); err == nil {
					offset = val
				}
			}
			continue
		}

		// 解析元数据标签
		if metaRe.MatchString(line) {
			matches := metaRe.FindStringSubmatch(line)
			if len(matches) == 3 {
				key := strings.ToLower(matches[1])
				value := strings.TrimSpace(matches[2])
				l.Meta[key] = value
			}
			continue
		}

		// 解析时间戳行（可能多个时间戳）
		timeMatches := timeRe.FindAllStringSubmatch(line, -1)
		if len(timeMatches) == 0 {
			continue // 畸形行，跳过
		}

		// 提取歌词文本（最后一个时间戳之后的内容）
		lastMatch := timeRe.FindAllString(line, -1)
		if len(lastMatch) == 0 {
			continue
		}
		lastIdx := timeRe.FindStringIndex(line)
		if lastIdx == nil {
			continue
		}
		// 找到最后一个时间戳的位置
		var lastPos int
		for _, m := range timeRe.FindAllStringIndex(line, -1) {
			lastPos = m[1]
		}
		text := strings.TrimSpace(line[lastPos:])
		if text == "" {
			continue // 无歌词文本，跳过
		}

		// 为每个时间戳创建歌词行
		for _, tm := range timeMatches {
			t, err := parseTime(tm[1], tm[2], tm[3])
			if err != nil {
				continue // 时间戳解析失败，跳过
			}
			// 应用全局偏移
			t += time.Duration(offset) * time.Millisecond

			l.Lines = append(l.Lines, lyrics.LyricsLine{
				Time: t,
				Text: text,
			})
		}
	}

	// 按时间排序
	sortLyrics(l.Lines)

	return l, nil
}

// parseTime 解析时间戳（mm:ss.xx 或 mm:ss.xxx）。
func parseTime(mm, ss, xx string) (time.Duration, error) {
	m, err := strconv.Atoi(mm)
	if err != nil {
		return 0, err
	}
	s, err := strconv.Atoi(ss)
	if err != nil {
		return 0, err
	}

	var ms int64
	if xx != "" {
		// xx 可能是 2 位或 3 位数字
		if len(xx) == 2 {
			// 2 位：乘以 10（如 .50 = 500ms）
			val, err := strconv.Atoi(xx)
			if err != nil {
				return 0, err
			}
			ms = int64(val) * 10
		} else {
			// 3 位：直接毫秒
			val, err := strconv.Atoi(xx)
			if err != nil {
				return 0, err
			}
			ms = int64(val)
		}
	}

	total := int64(m*60+s)*1000 + ms
	return time.Duration(total) * time.Millisecond, nil
}

// sortLyrics 按时间排序歌词行。
func sortLyrics(lines []lyrics.LyricsLine) {
	n := len(lines)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			if lines[i].Time > lines[j].Time {
				lines[i], lines[j] = lines[j], lines[i]
			}
		}
	}
}
