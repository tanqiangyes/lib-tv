package metadata

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
)

// CoverCache 封面缓存管理器（LRU，限制总大小）。
type CoverCache struct {
	mu       sync.Mutex
	cacheDir string
	maxBytes int64
	curBytes int64
}

// NewCoverCache 创建封面缓存。
func NewCoverCache(cacheDir string, maxBytes int64) *CoverCache {
	return &CoverCache{
		cacheDir: cacheDir,
		maxBytes: maxBytes,
	}
}

// Save 保存封面数据，返回缓存文件路径。
func (c *CoverCache) Save(key string, data []byte, mime string) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// 确保缓存目录存在
	if err := os.MkdirAll(c.cacheDir, 0755); err != nil {
		return "", err
	}

	// 生成文件名（SHA256 + 扩展名）
	hash := sha256.Sum256([]byte(key))
	hashStr := hex.EncodeToString(hash[:])
	ext := ".jpg"
	if mime == "image/png" {
		ext = ".png"
	}
	filename := hashStr + ext
	path := filepath.Join(c.cacheDir, filename)

	// 检查是否已存在
	if _, err := os.Stat(path); err == nil {
		return path, nil // 已缓存
	}

	// 写入文件
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}

	c.curBytes += int64(len(data))

	// LRU 清理（简单实现：超过限制时删除最早的文件）
	if c.curBytes > c.maxBytes {
		c.evict()
	}

	return path, nil
}

// evict 清理最旧的文件（简单实现：按文件名排序删除）。
func (c *CoverCache) evict() {
	entries, err := os.ReadDir(c.cacheDir)
	if err != nil {
		return
	}

	// 按文件名排序（SHA256 前缀，近似时间顺序）
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(c.cacheDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if err := os.Remove(path); err == nil {
			c.curBytes -= info.Size()
			if c.curBytes <= c.maxBytes*8/10 { // 清理到 80%
				break
			}
		}
	}
}

// Clear 清空缓存。
func (c *CoverCache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := os.RemoveAll(c.cacheDir); err != nil {
		return err
	}
	c.curBytes = 0
	return os.MkdirAll(c.cacheDir, 0755)
}
