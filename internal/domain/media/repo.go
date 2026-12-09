package media

import "context"

// LibraryRepository 是媒体库仓储端口（infrastructure/storage/sqlite 实现）。
// 查询接口（Search/Detail）随 #037 增补。
type LibraryRepository interface {
	// AddFolder 幂等添加目录（path UNIQUE）：已存在返回现有记录。
	AddFolder(ctx context.Context, path string, kind Kind) (Folder, error)
	RemoveFolder(ctx context.Context, id int64) error
	Folder(ctx context.Context, id int64) (Folder, error)
	Folders(ctx context.Context) ([]Folder, error)

	// MediaByFolder 返回目录下全部已入库文件的指纹（扫描 diff 输入）。
	MediaByFolder(ctx context.Context, folderID int64) (map[string]StoredMeta, error)
	// ApplyDiff 落库增量结果：批量事务（每 500 条），返回三类计数。
	ApplyDiff(ctx context.Context, folderID int64, res DiffResult) (inserted, updated, deleted int, err error)
	// UpdateMetadata 更新媒体元数据（技术信息 + 标签 + 封面路径）。
	UpdateMetadata(ctx context.Context, id int64, md *Metadata) error
}
