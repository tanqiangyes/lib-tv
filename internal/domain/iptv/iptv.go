// Package iptv 定义 IPTV 领域模型：ChannelGroup 和 Channel。
package iptv

import (
	"strings"
	"time"
)

// ChannelGroup 频道分组。
type ChannelGroup struct {
	ID   int64
	Name string
}

// Channel 频道。
type Channel struct {
	ID          int64
	GroupID     int64
	Name        string
	URL         string
	AltURLs     []string // 备用地址
	LogoURL     string
	IsFavorite  bool
	SourceID    string // 导入来源标识（文件路径或订阅 URL）
	CreatedAt   time.Time
}

// Valid 校验频道合法性。
func (c Channel) Valid() bool {
	if c.Name == "" || c.URL == "" {
		return false
	}
	// 校验 URL 是否是有效的 http/https 且包含域名
	if !strings.HasPrefix(c.URL, "http://") && !strings.HasPrefix(c.URL, "https://") {
		return false
	}
	// 检查是否有域名部分（不是简单的 invalid-url）
	if !strings.Contains(c.URL, ".") {
		return false
	}
	return true
}

// AddAltURL 添加备用地址（多源同频道）。
func (c *Channel) AddAltURL(url string) {
	for _, existing := range c.AltURLs {
		if existing == url {
			return
		}
	}
	c.AltURLs = append(c.AltURLs, url)
}
