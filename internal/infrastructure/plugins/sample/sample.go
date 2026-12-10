// Package sample 内置示例插件：演示 ContentSourcePlugin 接入方式（FR-24）。
//
// 这是一个端到端的示例内容源插件：从示例 URL 拉取可播放列表（Search），
// 解析可播放地址（Resolve），演示"搜索 → 取流 → 播放"完整链路。
package sample

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tanqiangyes/lib-tv/internal/domain/plugin"
)

// SamplePlugin 示例内容源插件。
type SamplePlugin struct {
	enabled bool
}

// New 创建示例插件。
func New() *SamplePlugin {
	return &SamplePlugin{}
}

// Descriptor 返回插件描述符。
func (p *SamplePlugin) Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		ID:      "sample-content-source",
		Name:    "示例内容源",
		Version: "1.0.0",
		Author:  "LibTV",
		Kinds:   []plugin.Kind{plugin.KindContentSource},
		DescKey: "plugin.sample.desc",
	}
}

// OnEnable 启用插件。
func (p *SamplePlugin) OnEnable(ctx context.Context) error {
	p.enabled = true
	return nil
}

// OnDisable 禁用插件。
func (p *SamplePlugin) OnDisable(ctx context.Context) error {
	p.enabled = false
	return nil
}

// sampleItem 示例内容条目。
type sampleItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Search 搜索内容（示例实现：返回预置列表）。
func (p *SamplePlugin) Search(ctx context.Context, q string, page int) ([]plugin.ContentItem, error) {
	if !p.enabled {
		return nil, fmt.Errorf("plugin disabled")
	}

	// 示例数据（实际插件会从网络拉取）
	items := []sampleItem{
		{ID: "sample-1", Title: "示例视频 1", URL: "https://example.com/video1.mp4"},
		{ID: "sample-2", Title: "示例视频 2", URL: "https://example.com/video2.mp4"},
	}

	// 简单过滤
	var out []plugin.ContentItem
	for _, item := range items {
		if q == "" || strings.Contains(item.Title, q) {
			out = append(out, plugin.ContentItem{ID: item.ID, Title: item.Title})
		}
	}
	return out, nil
}

// Resolve 解析播放地址（示例实现：返回预置地址）。
func (p *SamplePlugin) Resolve(ctx context.Context, itemID string) (plugin.Source, error) {
	if !p.enabled {
		return plugin.Source{}, fmt.Errorf("plugin disabled")
	}

	// 示例数据映射
	items := map[string]sampleItem{
		"sample-1": {URL: "https://example.com/video1.mp4"},
		"sample-2": {URL: "https://example.com/video2.mp4"},
	}

	item, ok := items[itemID]
	if !ok {
		return plugin.Source{}, fmt.Errorf("item %q not found", itemID)
	}

	return plugin.Source{URL: item.URL}, nil
}

// marshalJSON 序列化辅助（演示 JSON 用法）。
func marshalJSON(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}
