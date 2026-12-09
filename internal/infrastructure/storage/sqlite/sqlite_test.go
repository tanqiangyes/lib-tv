package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tanqiangyes/lib-tv/internal/domain/apperr"
	"github.com/tanqiangyes/lib-tv/internal/domain/settings"
)

// openMigrated 打开临时库并完成迁移，测试结束自动关闭。
func openMigrated(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "libtv.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestMigrateIdempotent(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "libtv.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	for i := 0; i < 2; i++ {
		if err := Migrate(db); err != nil {
			t.Fatalf("migrate run %d: %v", i+1, err)
		}
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if count != 2 {
		t.Fatalf("applied versions = %d, want 2（重复迁移不得重复记录）", count)
	}

	if _, err := db.Exec(`INSERT INTO settings (key, value) VALUES ('k', 'v')`); err != nil {
		t.Fatalf("settings 表不可用: %v", err)
	}
}

func TestMigrateFailureReturnsAppError(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "broken.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	db.Close() // 关闭后迁移必然失败

	err = Migrate(db)
	if err == nil {
		t.Fatal("closed db 上迁移必须失败")
	}
	var ae *apperr.AppError
	if !errors.As(err, &ae) || ae.Code != apperr.CodeDBMigrate {
		t.Fatalf("want E-DB-010 AppError, got %v", err)
	}
}

func TestSettingsRepositoryRoundtrip(t *testing.T) {
	db := openMigrated(t)
	ctx := context.Background()
	repo := NewSettingsRepository(db)

	if err := repo.Put(ctx, settings.KeyTheme, "dark"); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := repo.Put(ctx, settings.KeyTheme, "light"); err != nil {
		t.Fatalf("put overwrite: %v", err)
	}

	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("all: %v", err)
	}
	if all[settings.KeyTheme] != "light" {
		t.Fatalf("theme = %q, want light（upsert 语义）", all[settings.KeyTheme])
	}
}

func TestOpenFailsWhenPathIsDirectory(t *testing.T) {
	if _, err := Open(t.TempDir()); err == nil {
		t.Fatal("以目录作为库文件必须失败")
	}
}

func TestOpenFailsWhenParentIsFile(t *testing.T) {
	base := t.TempDir()
	blocker := filepath.Join(base, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	// 父路径是文件，MkdirAll 必然失败
	if _, err := Open(filepath.Join(blocker, "libtv.db")); err == nil {
		t.Fatal("父路径为文件时必须失败")
	}
}

func TestOpenTwiceSamePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "libtv.db")
	for i := 0; i < 2; i++ {
		db, err := Open(path)
		if err != nil {
			t.Fatalf("open run %d: %v", i+1, err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("close run %d: %v", i+1, err)
		}
	}
}

func TestRepoErrorsOnClosedDB(t *testing.T) {
	db := openMigrated(t)
	repo := NewSettingsRepository(db)
	db.Close()

	ctx := context.Background()
	if _, err := repo.All(ctx); err == nil {
		t.Fatal("closed db 上 All 必须失败")
	}
	if err := repo.Put(ctx, "k", "v"); err == nil {
		t.Fatal("closed db 上 Put 必须失败")
	}
}

func TestParseVersion(t *testing.T) {
	if v, ok := parseVersion("0001_init.sql"); !ok || v != 1 {
		t.Fatalf("parseVersion(0001_init.sql) = %d, %v; want 1, true", v, ok)
	}
	if v, ok := parseVersion("0002_add_play_progress.sql"); !ok || v != 2 {
		t.Fatalf("parseVersion(0002_add_play_progress.sql) = %d, %v; want 2, true", v, ok)
	}
	if _, ok := parseVersion("notamigration.sql"); ok {
		t.Fatal("非法文件名必须被拒绝")
	}
	if _, ok := parseVersion("00001_bad.sql"); ok {
		t.Fatal("5 位版本号必须被拒绝")
	}
}
