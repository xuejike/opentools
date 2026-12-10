package store

import (
	"database/sql"
	"fmt"
)

// App 表示一个已安装的应用。
type App struct {
	Path        string // 应用路径（主键）
	Name        string // 显示名称
	PinyinFull  string // 拼音全拼
	PinyinFirst string // 拼音首字母
	ID          string // 应用标识符（如 UWP 应用 ID）
	UpdatedAt   int64  // 更新时间戳
}

// SaveApp 保存或更新应用信息。
func (db *DB) SaveApp(app *App) error {
	_, err := db.conn.Exec(`
		INSERT INTO apps (path, name, pinyin_full, pinyin_first, id, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET
			name = excluded.name,
			pinyin_full = excluded.pinyin_full,
			pinyin_first = excluded.pinyin_first,
			id = excluded.id,
			updated_at = excluded.updated_at
	`, app.Path, app.Name, app.PinyinFull, app.PinyinFirst, app.ID, NowUnix())
	return err
}

// SaveApps 批量保存应用信息。
func (db *DB) SaveApps(apps []*App) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO apps (path, name, pinyin_full, pinyin_first, id, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET
			name = excluded.name,
			pinyin_full = excluded.pinyin_full,
			pinyin_first = excluded.pinyin_first,
			id = excluded.id,
			updated_at = excluded.updated_at
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := NowUnix()
	for _, app := range apps {
		if _, err := stmt.Exec(app.Path, app.Name, app.PinyinFull, app.PinyinFirst, app.ID, now); err != nil {
			return fmt.Errorf("保存应用 %s 失败: %w", app.Name, err)
		}
	}
	return tx.Commit()
}

// GetAllApps 获取所有已索引的应用。
func (db *DB) GetAllApps() ([]*App, error) {
	rows, err := db.conn.Query("SELECT path, name, pinyin_full, pinyin_first, id, updated_at FROM apps ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []*App
	for rows.Next() {
		app := &App{}
		if err := rows.Scan(&app.Path, &app.Name, &app.PinyinFull, &app.PinyinFirst, &app.ID, &app.UpdatedAt); err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	return apps, rows.Err()
}

// DeleteApp 删除应用索引。
func (db *DB) DeleteApp(path string) error {
	_, err := db.conn.Exec("DELETE FROM apps WHERE path = ?", path)
	return err
}

// DeleteAppsByPaths 批量删除应用索引。
func (db *DB) DeleteAppsByPaths(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("DELETE FROM apps WHERE path = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, path := range paths {
		if _, err := stmt.Exec(path); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// IncrementUsage 增加应用的使用次数。
func (db *DB) IncrementUsage(appPath string) error {
	_, err := db.conn.Exec(`
		INSERT INTO usage_count (app_path, count, last_used)
		VALUES (?, 1, ?)
		ON CONFLICT(app_path) DO UPDATE SET
			count = count + 1,
			last_used = excluded.last_used
	`, appPath, NowUnix())
	return err
}

// GetUsageCount 获取应用的使用次数。
func (db *DB) GetUsageCount(appPath string) (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT count FROM usage_count WHERE app_path = ?", appPath).Scan(&count)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

// GetAllUsageCounts 获取所有应用的使用次数。
// 返回 map[appPath]count。
func (db *DB) GetAllUsageCounts() (map[string]int, error) {
	rows, err := db.conn.Query("SELECT app_path, count FROM usage_count")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var path string
		var count int
		if err := rows.Scan(&path, &count); err != nil {
			return nil, err
		}
		counts[path] = count
	}
	return counts, rows.Err()
}
