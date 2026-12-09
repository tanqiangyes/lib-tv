// Package scanner 实现媒体目录扫描端口（MediaScanner）：遍历 + 增量 diff。
//
// 算法（SPEC §5.1）：
//  1. Walk 目录（跳过符号链接、隐藏目录、系统回收目录）；
//  2. 按扩展名白名单识别媒体文件，指纹 = path+size+mtime；
//  3. 与 known 指纹 diff → 新增/更新/删除三类操作；
//  4. 遍历过程经 onProgress 上报，ctx 取消即中止。
//
// 纯逻辑无数据库依赖（known 由仓储提供，结果由仓储落库）。
package scanner

import (
	"context"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

// hiddenDirNames 额外跳过的系统目录。
var hiddenDirNames = map[string]bool{
	"$recycle.bin":              true,
	"system volume information": true,
	"lost+found":                true,
}

// Scanner 是 MediaScanner 的文件系统实现。
type Scanner struct {
	// Now 供测试注入时间（缺省 time.Now）。
	Now func() time.Time
}

var _ media.MediaScanner = (*Scanner)(nil)

func (s *Scanner) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Diff 遍历 root 并与已知指纹比对，产出增量结果（SPEC §5.1 步骤 1-3）。
// 落库（步骤 4 批量事务）由仓储 ApplyDiff 执行，不在本端口职责内。
func (s *Scanner) Diff(ctx context.Context, root string, kind media.Kind,
	known map[string]media.StoredMeta, onProgress func(done, total int)) (media.DiffResult, error) {

	found := map[string]media.MediaItem{}
	var order []string
	done := 0

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // 单文件/目录不可读：跳过，不中断整轮（错误策略见 PRD US-005）
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			// 跳过隐藏目录与系统目录；跳过符号链接目录（防环）
			if name != "." && (strings.HasPrefix(name, ".") || hiddenDirNames[name]) {
				return filepath.SkipDir
			}
			if !d.Type().IsDir() && d.Type()&fs.ModeSymlink != 0 {
				return filepath.SkipDir
			}
			return nil
		}
		// 符号链接文件跳过
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		fileKind, ok := media.KindByPath(path)
		if !ok || fileKind != kind {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		item := media.MediaItem{
			Kind:      kind,
			Path:      path,
			Title:     media.TitleFromPath(path),
			Size:      info.Size(),
			MTime:     info.ModTime().Truncate(time.Second), // 指纹用文件修改时间（秒精度）
			AddedAt:   s.now(),
			UpdatedAt: s.now(),
		}
		found[path] = item
		order = append(order, path)
		done++
		if onProgress != nil {
			onProgress(done, len(order))
		}
		return nil
	})
	if err != nil && err != context.Canceled && err != context.DeadlineExceeded {
		return media.DiffResult{}, err
	}

	res := media.DiffResult{}
	sort.Strings(order)
	for _, path := range order {
		item := found[path]
		if k, existed := known[path]; !existed {
			res.ToInsert = append(res.ToInsert, item)
		} else if k.Size != item.Size || !k.MTime.Equal(item.MTime) {
			item.ID = k.ID
			res.ToUpdate = append(res.ToUpdate, item)
			res.ToUpdateIDs = append(res.ToUpdateIDs, k.ID)
		}
	}
	// known 有而磁盘无 → 删除
	for path, k := range known {
		if _, stillThere := found[path]; !stillThere {
			res.ToDeleteIDs = append(res.ToDeleteIDs, k.ID)
		}
	}
	sort.Slice(res.ToDeleteIDs, func(i, j int) bool { return res.ToDeleteIDs[i] < res.ToDeleteIDs[j] })
	return res, nil
}
