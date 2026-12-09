package sqlite

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/apperr"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

var versionRe = regexp.MustCompile(`^(\d{4})_[a-z0-9_]+\.sql$`)

// Migrate 执行前进式迁移：按文件名版本序，未应用的迁移各自在事务中执行。
// 迁移失败回滚该事务并返回 E-DB-010；重复执行幂等（SPEC §3.3）。
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "create schema_migrations")
	}

	applied := map[int64]bool{}
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "query applied versions")
	}
	defer rows.Close()
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "scan applied version")
		}
		applied[v] = true
	}
	if err := rows.Err(); err != nil {
		return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "iterate applied versions")
	}

	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "read embedded migrations")
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		version, ok := parseVersion(name)
		if !ok {
			return apperr.New(apperr.CodeDBMigrate, apperr.MsgDBMigrate,
				fmt.Errorf("migration file %q does not match NNNN_name.sql", name))
		}
		if applied[version] {
			continue
		}

		script, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "read "+name)
		}

		tx, err := db.Begin()
		if err != nil {
			return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "begin "+name)
		}
		if _, err := tx.Exec(string(script)); err != nil {
			_ = tx.Rollback()
			return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "apply "+name)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`,
			version, time.Now().UTC().Format(time.RFC3339)); err != nil {
			_ = tx.Rollback()
			return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "record "+name)
		}
		if err := tx.Commit(); err != nil {
			return apperr.Wrap(apperr.CodeDBMigrate, apperr.MsgDBMigrate, err, "commit "+name)
		}
	}
	return nil
}

// parseVersion 从迁移文件名解析版本号；文件名不符合 NNNN_name.sql 时返回 false。
func parseVersion(name string) (int64, bool) {
	m := versionRe.FindStringSubmatch(name)
	if m == nil {
		return 0, false
	}
	var version int64
	if _, err := fmt.Sscanf(m[1], "%d", &version); err != nil {
		return 0, false
	}
	return version, true
}
