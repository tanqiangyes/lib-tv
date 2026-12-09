// Package subtitle 提供字幕发现器：自动发现同目录同名/近似名字幕文件。
package subtitle

import (
	"os"
	"path/filepath"
	"strings"
)

// subtitleExts 字幕扩展名白名单（FR-14）。
var subtitleExts = []string{".srt", ".ass", ".ssa", ".vtt"}

// Finder 字幕发现器。
type Finder struct{}

// Find 发现同目录同名/近似名字幕文件。
// 规则：
//   - 精确同名：视频文件名去扩展名 + 字幕扩展名（如 video.mp4 → video.srt）
//   - 近似名：视频文件名去扩展名 + 语言/变体后缀（如 video.zh.srt, video.en.ass）
//   - 大小写不敏感
func (f *Finder) Find(videoPath string) []string {
	dir := filepath.Dir(videoPath)
	base := filepath.Base(videoPath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	// 收集同目录所有字幕文件
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var found []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fileName := entry.Name()
		fileExt := strings.ToLower(filepath.Ext(fileName))
		if !isSubtitleExt(fileExt) {
			continue
		}
		// 检查是否匹配：精确同名或近似名（name.语言.扩展）
		if f.matches(name, strings.TrimSuffix(fileName, fileExt)) {
			found = append(found, filepath.Join(dir, fileName))
		}
	}
	return found
}

// matches 检查字幕文件名是否匹配视频文件名。
// 匹配规则：
//   - 精确匹配：video.srt
//   - 语言变体：video.zh.srt, video.en.ass, video.zh-cn.vtt
//   - 大小写不敏感
func (f *Finder) matches(videoName, subName string) bool {
	videoName = strings.ToLower(videoName)
	subName = strings.ToLower(subName)

	// 精确匹配
	if subName == videoName {
		return true
	}

	// 语言变体：video.语言.扩展（如 video.zh, video.en, video.zh-cn）
	if strings.HasPrefix(subName, videoName+".") {
		suffix := subName[len(videoName)+1:]
		// 检查后缀是否是语言代码（2-5个字母/数字/连字符）
		if len(suffix) >= 2 && len(suffix) <= 5 {
			for _, c := range suffix {
				if !isLangChar(c) {
					return false
				}
			}
			return true
		}
	}

	return false
}

// isSubtitleExt 检查是否为字幕扩展名。
func isSubtitleExt(ext string) bool {
	for _, v := range subtitleExts {
		if ext == v {
			return true
		}
	}
	return false
}

// isLangChar 检查是否为语言代码字符（字母、数字、连字符）。
func isLangChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-'
}
