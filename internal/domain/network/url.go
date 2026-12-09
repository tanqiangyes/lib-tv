// Package network 提供网络流相关工具：URL 校验、HLS 检测。
package network

import (
	"net/url"
	"strings"
)

// ValidStreamURL 校验网络流 URL（FR-3）。
// 规则：
//   - scheme ∈ http, https（拒绝 file://, data:// 等）
//   - 长度 ≤ 2048
//   - 非空
func ValidStreamURL(rawURL string) bool {
	if rawURL == "" || len(rawURL) > 2048 {
		return false
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

// IsHLS 检测是否为 HLS（m3u8）流。
func IsHLS(rawURL string) bool {
	lower := strings.ToLower(rawURL)
	return strings.HasSuffix(lower, ".m3u8") || strings.Contains(lower, ".m3u8?")
}

// StreamType 流类型。
type StreamType string

const (
	StreamHTTP StreamType = "http"
	StreamHLS  StreamType = "hls"
)

// DetectStreamType 检测流类型。
func DetectStreamType(rawURL string) StreamType {
	if IsHLS(rawURL) {
		return StreamHLS
	}
	return StreamHTTP
}
