// Package m3u 提供 m3u/m3u8 播放列表解析器。
package m3u

import (
	"bufio"
	"context"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/tanqiangyes/lib-tv/internal/domain/iptv"
)

// Parser m3u 解析器。
type Parser struct{}

// extinfRe EXTINF 行正则：#EXTINF:-1 tvg-id="id" tvg-name="name" tvg-logo="logo" group-title="group",频道名
var extinfRe = regexp.MustCompile(`^#EXTINF:(-?\d+)\s*(.*?),(.*)$`)

// attrRe 属性正则：key="value"（支持连字符）
var attrRe = regexp.MustCompile(`([a-zA-Z0-9_-]+)="([^"]*)"`)

// ParseResult 解析结果。
type ParseResult struct {
	Channels []iptv.Channel
	Groups   []iptv.ChannelGroup
	Warnings []string // 畸形行告警
}

// Parse 解析 m3u 文件（本地文件或远程 URL）。
func (p *Parser) Parse(ctx context.Context, path string) (*ParseResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return p.ParseReader(bufio.NewScanner(f), path)
}

// ParseReader 从 Reader 解析 m3u 内容。
func (p *Parser) ParseReader(scanner *bufio.Scanner, sourceID string) (*ParseResult, error) {
	result := &ParseResult{
		Channels: []iptv.Channel{},
		Groups:   []iptv.ChannelGroup{},
		Warnings: []string{},
	}

	var currentChannel *iptv.Channel
	var currentGroup string
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// 解析 EXTINF 行
		if extinfRe.MatchString(line) {
			// 完成上一个频道（如果有）
			if currentChannel != nil {
				if currentChannel.Valid() {
					if currentGroup != "" {
						currentChannel.GroupID = p.getGroupID(result, currentGroup)
					}
					result.Channels = append(result.Channels, *currentChannel)
				} else {
					// 频道无效：添加告警
					result.Warnings = append(result.Warnings, "invalid channel: "+currentChannel.Name+" (URL: "+currentChannel.URL+")")
				}
			}

			// 创建新频道
			matches := extinfRe.FindStringSubmatch(line)
			if len(matches) == 4 {
				currentChannel = &iptv.Channel{
					SourceID: sourceID,
				}

				// 解析属性
				attrs := attrRe.FindAllStringSubmatch(matches[2], -1)
				for _, attr := range attrs {
					key := strings.ToLower(attr[1])
					value := strings.TrimSpace(attr[2])
					switch key {
					case "tvg-name":
						currentChannel.Name = value
					case "tvg-logo":
						currentChannel.LogoURL = value
					case "group-title":
						currentGroup = value
					}
				}

				// 频道名（逗号后的内容）
				if currentChannel.Name == "" {
					currentChannel.Name = strings.TrimSpace(matches[3])
				}
			}
			continue
		}

		// 解析 URL 行（非注释、非空）
		if strings.HasPrefix(line, "#") {
			continue // 跳过注释行
		}
		urlStr := strings.TrimSpace(line)

		// 添加到当前频道
		if currentChannel != nil {
			if urlStr == "" {
				result.Warnings = append(result.Warnings, "line "+strconv.Itoa(lineNum)+": empty URL")
				continue
			}

			// 校验 URL（http/https）
			if strings.HasPrefix(urlStr, "http://") || strings.HasPrefix(urlStr, "https://") {
				if currentChannel.URL == "" {
					currentChannel.URL = urlStr
				} else {
					// 多源：添加到备用地址
					currentChannel.AddAltURL(urlStr)
				}
			} else {
				result.Warnings = append(result.Warnings, "line "+strconv.Itoa(lineNum)+": invalid URL: "+urlStr)
			}
		} else {
			result.Warnings = append(result.Warnings, "line "+strconv.Itoa(lineNum)+": URL without EXTINF: "+urlStr)
		}
	}

	// 完成最后一个频道
	if currentChannel != nil && currentChannel.Valid() {
		if currentGroup != "" {
			currentChannel.GroupID = p.getGroupID(result, currentGroup)
		}
		result.Channels = append(result.Channels, *currentChannel)
	} else if currentChannel != nil {
		// 频道无效：添加告警
		result.Warnings = append(result.Warnings, "invalid channel: "+currentChannel.Name+" (URL: "+currentChannel.URL+")")
	}

	// 去重：同组同名同 URL
	result.Channels = p.dedup(result.Channels)

	return result, nil
}

// getGroupID 获取或创建分组 ID。
func (p *Parser) getGroupID(result *ParseResult, name string) int64 {
	for i, g := range result.Groups {
		if g.Name == name {
			return int64(i + 1)
		}
	}
	result.Groups = append(result.Groups, iptv.ChannelGroup{
		Name: name,
	})
	return int64(len(result.Groups))
}

// dedup 去重：同组同名同 URL 只保留第一个。
func (p *Parser) dedup(channels []iptv.Channel) []iptv.Channel {
	seen := make(map[string]bool)
	var result []iptv.Channel

	for _, ch := range channels {
		key := strconv.FormatInt(ch.GroupID, 10) + "|" + ch.Name + "|" + ch.URL
		if !seen[key] {
			seen[key] = true
			result = append(result, ch)
		}
	}

	return result
}
