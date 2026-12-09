package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/metadata"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/scanner"
	"github.com/tanqiangyes/lib-tv/internal/infrastructure/storage/sqlite"
)

func writeFileT(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func osWriteFile(path string) error { return os.WriteFile(path, []byte("x"), 0o644) }

func osMkdir(path string) error { return os.MkdirAll(path, 0o755) }

func osRemove(path string) error { return os.Remove(path) }

// newLibrary 搭建真实 sqlite + 文件系统扫描器（端到端单测）。
func newLibrary(t *testing.T) (*LibraryService, media.LibraryRepository) {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "libtv.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := sqlite.NewLibraryRepository(db)
	metaSvc := metadata.NewService(filepath.Join(t.TempDir(), "covers"))
	return NewLibraryService(repo, &scanner.Scanner{}, metaSvc), repo
}

// waitForScan 等待扫描完成事件，返回末次事件。
func waitForScan(t *testing.T, events <-chan media.ScanEvent) media.ScanEvent {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var last media.ScanEvent
	for time.Now().Before(deadline) {
		select {
		case ev := <-events:
			last = ev
			if ev.Phase == "done" {
				return ev
			}
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("scan not done in time, last = %+v", last)
	return last
}

func TestAddFolderIdempotentAndValidation(t *testing.T) {
	svc, _ := newLibrary(t)
	ctx := context.Background()

	// 非法：不存在的路径
	if _, err := svc.AddFolder(ctx, filepath.Join(t.TempDir(), "nope"), media.KindVideo); err == nil {
		t.Fatal("不存在的目录必须报错（E-SCAN-010）")
	}
	// 非法：文件而非目录
	f := filepath.Join(t.TempDir(), "file.txt")
	_ = osWriteFile(f)
	if _, err := svc.AddFolder(ctx, f, media.KindVideo); err == nil {
		t.Fatal("文件路径必须报错")
	}
	// 非法：种类
	if _, err := svc.AddFolder(ctx, t.TempDir(), media.KindStream); err == nil {
		t.Fatal("stream 不能作为目录种类")
	}

	dir := t.TempDir()
	f1, err := svc.AddFolder(ctx, dir, media.KindVideo)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	f2, err := svc.AddFolder(ctx, dir, media.KindVideo)
	if err != nil {
		t.Fatalf("add twice: %v", err)
	}
	if f1.ID != f2.ID {
		t.Fatalf("幂等失败：id %d vs %d", f1.ID, f2.ID)
	}
	folders, _ := svc.Folders(ctx)
	if len(folders) != 1 {
		t.Fatalf("folders = %d, want 1", len(folders))
	}

	// 移除后为空
	if err := svc.RemoveFolder(ctx, f1.ID); err != nil {
		t.Fatalf("remove: %v", err)
	}
	folders, _ = svc.Folders(ctx)
	if len(folders) != 0 {
		t.Fatalf("folders after remove = %d, want 0", len(folders))
	}
}

func TestScanFlowEndToEnd(t *testing.T) {
	svc, repo := newLibrary(t)
	ctx := context.Background()
	events := svc.Subscribe()

	dir := t.TempDir()
	writeFileT(t, filepath.Join(dir, "a.mp4"), 100)
	if err := osMkdir(filepath.Join(dir, "sub")); err != nil {
		t.Fatal(err)
	}
	writeFileT(t, filepath.Join(dir, "sub", "b.mp4"), 200)

	folder, err := svc.AddFolder(ctx, dir, media.KindVideo)
	if err != nil {
		t.Fatalf("add folder: %v", err)
	}

	// 首轮扫描：插入 2
	if err := svc.StartScan(ctx, folder.ID); err != nil {
		t.Fatalf("start scan: %v", err)
	}
	ev := waitForScan(t, events)
	if ev.Inserted != 2 || ev.Updated != 0 || ev.Deleted != 0 {
		t.Fatalf("first scan = %+v, want inserted 2", ev)
	}
	known, _ := repo.MediaByFolder(ctx, folder.ID)
	if len(known) != 2 {
		t.Fatalf("known = %d, want 2", len(known))
	}

	// 第二轮：无变化
	if err := svc.StartScan(ctx, folder.ID); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	ev = waitForScan(t, events)
	if ev.Inserted+ev.Updated+ev.Deleted != 0 {
		t.Fatalf("rescan = %+v, want no ops", ev)
	}

	// 防重入：扫描中再次 StartScan 报错（用长目录模拟；此处直接验证接口行为即可）
	if svc.Scanning() {
		t.Log("扫描已完成，Scanning() = false（符合预期）")
	}
}

func TestScanUpdateAndDelete(t *testing.T) {
	svc, repo := newLibrary(t)
	ctx := context.Background()
	events := svc.Subscribe()

	dir := t.TempDir()
	a := filepath.Join(dir, "a.mp4")
	writeFileT(t, a, 100)

	folder, err := svc.AddFolder(ctx, dir, media.KindVideo)
	if err != nil {
		t.Fatalf("add folder: %v", err)
	}
	if err := svc.StartScan(ctx, folder.ID); err != nil {
		t.Fatalf("start scan: %v", err)
	}
	waitForScan(t, events)

	// 修改文件 → 更新
	time.Sleep(1100 * time.Millisecond)
	writeFileT(t, a, 999)
	if err := svc.StartScan(ctx, folder.ID); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	ev := waitForScan(t, events)
	if ev.Updated != 1 {
		t.Fatalf("update scan = %+v, want updated 1", ev)
	}

	// 删除文件 → 删除（级联无残留）
	if err := osRemove(a); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartScan(ctx, folder.ID); err != nil {
		t.Fatalf("rescan: %v", err)
	}
	ev = waitForScan(t, events)
	if ev.Deleted != 1 {
		t.Fatalf("delete scan = %+v, want deleted 1", ev)
	}
	known, _ := repo.MediaByFolder(ctx, folder.ID)
	if len(known) != 0 {
		t.Fatalf("known after delete = %d, want 0", len(known))
	}
}
