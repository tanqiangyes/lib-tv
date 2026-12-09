package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
)

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestDiffInsertUpdateDelete(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(base, ".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(base, "a.mp4"), 100)
	writeFile(t, filepath.Join(base, "b.txt"), 50)             // 非媒体：跳过
	writeFile(t, filepath.Join(base, "sub", "c.mp3"), 200)     // 音频文件：视频扫描器跳过
	writeFile(t, filepath.Join(base, ".hidden", "x.mp4"), 300) // 隐藏目录：跳过

	s := &Scanner{}
	ctx := context.Background()

	// 首轮扫描（视频）：仅 a.mp4（b.txt 非媒体、c.mp3 是音频、x.mp4 在隐藏目录）
	res, err := s.Diff(ctx, base, media.KindVideo, nil, nil)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if len(res.ToInsert) != 1 || filepath.Base(res.ToInsert[0].Path) != "a.mp4" {
		t.Fatalf("insert = %+v, want [a.mp4]", res.ToInsert)
	}

	// 音频目录：仅 c.mp3
	res, err = s.Diff(ctx, base, media.KindAudio, nil, nil)
	if err != nil {
		t.Fatalf("diff audio: %v", err)
	}
	if len(res.ToInsert) != 1 || filepath.Base(res.ToInsert[0].Path) != "c.mp3" {
		t.Fatalf("audio insert = %+v, want [c.mp3]", res.ToInsert)
	}

	// 已知指纹且未变化：无操作
	aPath := filepath.Join(base, "a.mp4")
	known := map[string]media.StoredMeta{
		aPath: {ID: 7, Size: 100, MTime: time.Now().Truncate(time.Second)},
	}
	fi, _ := os.Stat(aPath)
	known[aPath] = media.StoredMeta{ID: 7, Size: 100, MTime: fi.ModTime().Truncate(time.Second)}
	res, err = s.Diff(ctx, base, media.KindVideo, known, nil)
	if err != nil {
		t.Fatalf("diff unchanged: %v", err)
	}
	if len(res.ToInsert)+len(res.ToUpdate)+len(res.ToDeleteIDs) != 0 {
		t.Fatalf("unchanged scan produced ops: %+v", res)
	}

	// 修改 a.mp4（内容变化 → size/mtime 变化）：更新
	time.Sleep(1100 * time.Millisecond) // 保证 mtime 秒精度变化
	writeFile(t, aPath, 555)
	res, err = s.Diff(ctx, base, media.KindVideo, known, nil)
	if err != nil {
		t.Fatalf("diff changed: %v", err)
	}
	if len(res.ToUpdate) != 1 || res.ToUpdate[0].ID != 7 || res.ToUpdate[0].Size != 555 {
		t.Fatalf("update = %+v, want id 7 size 555", res.ToUpdate)
	}

	// 删除 a.mp4：删除操作
	if err := os.Remove(aPath); err != nil {
		t.Fatal(err)
	}
	res, err = s.Diff(ctx, base, media.KindVideo, known, nil)
	if err != nil {
		t.Fatalf("diff deleted: %v", err)
	}
	if len(res.ToDeleteIDs) != 1 || res.ToDeleteIDs[0] != 7 {
		t.Fatalf("delete = %v, want [7]", res.ToDeleteIDs)
	}
}

func TestDiffProgressAndCancel(t *testing.T) {
	base := t.TempDir()
	for i := 0; i < 5; i++ {
		writeFile(t, filepath.Join(base, string(rune('a'+i))+".mp4"), 10)
	}
	s := &Scanner{}

	// 进度回调触发
	called := false
	res, err := s.Diff(context.Background(), base, media.KindVideo, nil,
		func(done, total int) { called = true })
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if !called || len(res.ToInsert) != 5 {
		t.Fatalf("progress called=%v inserts=%d", called, len(res.ToInsert))
	}

	// 取消：回调里立刻取消 → 少于全部文件
	ctx, cancel := context.WithCancel(context.Background())
	res, err = s.Diff(ctx, base, media.KindVideo, nil,
		func(done, total int) { cancel() })
	if err != nil {
		t.Fatalf("cancelled diff must not error: %v", err)
	}
	if len(res.ToInsert) >= 5 {
		t.Fatalf("cancelled scan returned full result: %d", len(res.ToInsert))
	}
}

func TestTitleFromPath(t *testing.T) {
	if got := media.TitleFromPath(`D:\Movies\Some.Movie.2024.mkv`); got != "Some.Movie.2024" {
		t.Fatalf("title = %q", got)
	}
}
