// Package scheduler 提供定时任务调度内核。
// 本文件实现 SQLite 存储层。
package scheduler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteStore SQLite 存储实现
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore 创建 SQLite 存储
func NewSQLiteStore(dataDir string) (*SQLiteStore, error) {
	// 创建目录
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("create scheduler dir: %w", err)
	}

	dbPath := filepath.Join(dataDir, "tasks.db")
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// 初始化表结构
	if err := initSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return &SQLiteStore{db: db}, nil
}

// initSchema 初始化表结构
func initSchema(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS tasks (
    id           TEXT PRIMARY KEY,
    owner        TEXT NOT NULL,
    name         TEXT NOT NULL,
    kind         TEXT NOT NULL,
    spec         TEXT NOT NULL,
    payload      TEXT,
    notify       TEXT,
    misfire      TEXT NOT NULL DEFAULT 'skip',
    enabled      INTEGER NOT NULL DEFAULT 1,
    next_run_at  INTEGER,
    last_run_at  INTEGER,
    last_status  TEXT,
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL,
    UNIQUE(owner, name)
);

CREATE INDEX IF NOT EXISTS idx_tasks_owner ON tasks(owner);
CREATE INDEX IF NOT EXISTS idx_tasks_next_run ON tasks(next_run_at);

CREATE TABLE IF NOT EXISTS runs (
    task_id      TEXT NOT NULL,
    scheduled_at INTEGER NOT NULL,
    fired_at     INTEGER NOT NULL,
    status       TEXT NOT NULL,
    detail       TEXT,
    PRIMARY KEY (task_id, scheduled_at)
);

CREATE INDEX IF NOT EXISTS idx_runs_task ON runs(task_id, scheduled_at DESC);
`
	_, err := db.Exec(schema)
	return err
}

// Close 关闭
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// ListTasks 列出全部任务
func (s *SQLiteStore) ListTasks(ctx context.Context) ([]*Task, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, owner, name, kind, spec, payload, notify, misfire, enabled,
		       next_run_at, last_run_at, last_status, created_at, updated_at
		FROM tasks
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// GetTask 获取任务
func (s *SQLiteStore) GetTask(ctx context.Context, id string) (*Task, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, owner, name, kind, spec, payload, notify, misfire, enabled,
		       next_run_at, last_run_at, last_status, created_at, updated_at
		FROM tasks WHERE id = ?
	`, id)

	return scanTaskRow(row)
}

// GetTaskByOwnerAndName 按归属和名字获取任务
func (s *SQLiteStore) GetTaskByOwnerAndName(ctx context.Context, owner, name string) (*Task, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, owner, name, kind, spec, payload, notify, misfire, enabled,
		       next_run_at, last_run_at, last_status, created_at, updated_at
		FROM tasks WHERE owner = ? AND name = ?
	`, owner, name)

	return scanTaskRow(row)
}

// ListTasksByOwner 按归属列出任务
func (s *SQLiteStore) ListTasksByOwner(ctx context.Context, owner string) ([]*Task, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, owner, name, kind, spec, payload, notify, misfire, enabled,
		       next_run_at, last_run_at, last_status, created_at, updated_at
		FROM tasks WHERE owner = ?
		ORDER BY next_run_at
	`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// CountTasksByOwner 统计归属任务数
func (s *SQLiteStore) CountTasksByOwner(ctx context.Context, owner string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks WHERE owner = ?`, owner).Scan(&count)
	return count, err
}

// SaveTask 保存任务（插入或更新）
func (s *SQLiteStore) SaveTask(ctx context.Context, task *Task) error {
	specJSON, err := json.Marshal(task.Spec)
	if err != nil {
		return err
	}

	var nextRunAt, lastRunAt *int64
	if task.NextRunAt != nil {
		ms := task.NextRunAt.UnixMilli()
		nextRunAt = &ms
	}
	if task.LastRunAt != nil {
		ms := task.LastRunAt.UnixMilli()
		lastRunAt = &ms
	}

	enabled := 0
	if task.Enabled {
		enabled = 1
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO tasks (id, owner, name, kind, spec, payload, notify, misfire, enabled,
		                   next_run_at, last_run_at, last_status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(owner, name) DO UPDATE SET
			kind = excluded.kind,
			spec = excluded.spec,
			payload = excluded.payload,
			notify = excluded.notify,
			misfire = excluded.misfire,
			enabled = excluded.enabled,
			next_run_at = excluded.next_run_at,
			last_run_at = excluded.last_run_at,
			last_status = excluded.last_status,
			updated_at = excluded.updated_at
	`, task.ID, task.Owner, task.Name, task.Kind, string(specJSON),
		string(task.Payload), task.Notify, task.Misfire, enabled,
		nextRunAt, lastRunAt, task.LastStatus,
		task.CreatedAt.UnixMilli(), task.UpdatedAt.UnixMilli())

	return err
}

// DeleteTask 删除任务
func (s *SQLiteStore) DeleteTask(ctx context.Context, id string) error {
	// 同时删除历史
	_, err := s.db.ExecContext(ctx, `DELETE FROM runs WHERE task_id = ?`, id)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id)
	return err
}

// DeleteTasksByOwner 删除归属的全部任务
func (s *SQLiteStore) DeleteTasksByOwner(ctx context.Context, owner string) error {
	// 先获取任务 ID 列表
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM tasks WHERE owner = ?`, owner)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()

	// 删除历史
	for _, id := range ids {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM runs WHERE task_id = ?`, id); err != nil {
			return err
		}
	}

	// 删除任务
	_, err = s.db.ExecContext(ctx, `DELETE FROM tasks WHERE owner = ?`, owner)
	return err
}

// ListRuns 列出执行历史
func (s *SQLiteStore) ListRuns(ctx context.Context, taskID string, limit int) ([]*Run, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT task_id, scheduled_at, fired_at, status, detail
		FROM runs WHERE task_id = ?
		ORDER BY scheduled_at DESC
		LIMIT ?
	`, taskID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*Run
	for rows.Next() {
		var r Run
		var scheduledAt, firedAt int64
		var detail sql.NullString
		if err := rows.Scan(&r.TaskID, &scheduledAt, &firedAt, &r.Status, &detail); err != nil {
			return nil, err
		}
		r.ScheduledAt = time.UnixMilli(scheduledAt)
		r.FiredAt = time.UnixMilli(firedAt)
		if detail.Valid {
			r.Detail = detail.String
		}
		runs = append(runs, &r)
	}
	return runs, rows.Err()
}

// SaveRun 保存执行记录
func (s *SQLiteStore) SaveRun(ctx context.Context, run *Run) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO runs (task_id, scheduled_at, fired_at, status, detail)
		VALUES (?, ?, ?, ?, ?)
	`, run.TaskID, run.ScheduledAt.UnixMilli(), run.FiredAt.UnixMilli(),
		run.Status, run.Detail)
	return err
}

// TrimRuns 裁剪历史
func (s *SQLiteStore) TrimRuns(ctx context.Context, taskID string, maxCount int, maxAge time.Duration) error {
	cutoff := time.Now().Add(-maxAge).UnixMilli()

	// 删除超过最大年龄的
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM runs WHERE task_id = ? AND scheduled_at < ?
	`, taskID, cutoff)
	if err != nil {
		return err
	}

	// 删除超过最大数量的（保留最新的 maxCount 条）
	_, err = s.db.ExecContext(ctx, `
		DELETE FROM runs WHERE task_id = ? AND scheduled_at NOT IN (
			SELECT scheduled_at FROM runs WHERE task_id = ?
			ORDER BY scheduled_at DESC LIMIT ?
		)
	`, taskID, taskID, maxCount)
	return err
}

// scanner 接口
type scanner interface {
	Scan(dest ...any) error
}

// scanTask 从 rows 扫描任务
func scanTask(rows *sql.Rows) (*Task, error) {
	var t Task
	var kind, specJSON, misfire string
	var payload, notify sql.NullString
	var enabled int
	var nextRunAt, lastRunAt sql.NullInt64
	var lastStatus sql.NullString
	var createdAt, updatedAt int64

	err := rows.Scan(
		&t.ID, &t.Owner, &t.Name, &kind, &specJSON, &payload, &notify,
		&misfire, &enabled, &nextRunAt, &lastRunAt, &lastStatus,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}

	t.Kind = TaskKind(kind)
	t.Misfire = MisfirePolicy(misfire)
	t.Enabled = enabled != 0
	t.CreatedAt = time.UnixMilli(createdAt)
	t.UpdatedAt = time.UnixMilli(updatedAt)

	if err := json.Unmarshal([]byte(specJSON), &t.Spec); err != nil {
		return nil, err
	}
	if payload.Valid {
		t.Payload = json.RawMessage(payload.String)
	}
	if notify.Valid {
		t.Notify = notify.String
	}
	if nextRunAt.Valid {
		tm := time.UnixMilli(nextRunAt.Int64)
		t.NextRunAt = &tm
	}
	if lastRunAt.Valid {
		tm := time.UnixMilli(lastRunAt.Int64)
		t.LastRunAt = &tm
	}
	if lastStatus.Valid {
		t.LastStatus = lastStatus.String
	}

	return &t, nil
}

// scanTaskRow 从 row 扫描任务
func scanTaskRow(row *sql.Row) (*Task, error) {
	var t Task
	var kind, specJSON, misfire string
	var payload, notify sql.NullString
	var enabled int
	var nextRunAt, lastRunAt sql.NullInt64
	var lastStatus sql.NullString
	var createdAt, updatedAt int64

	err := row.Scan(
		&t.ID, &t.Owner, &t.Name, &kind, &specJSON, &payload, &notify,
		&misfire, &enabled, &nextRunAt, &lastRunAt, &lastStatus,
		&createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	t.Kind = TaskKind(kind)
	t.Misfire = MisfirePolicy(misfire)
	t.Enabled = enabled != 0
	t.CreatedAt = time.UnixMilli(createdAt)
	t.UpdatedAt = time.UnixMilli(updatedAt)

	if err := json.Unmarshal([]byte(specJSON), &t.Spec); err != nil {
		return nil, err
	}
	if payload.Valid {
		t.Payload = json.RawMessage(payload.String)
	}
	if notify.Valid {
		t.Notify = notify.String
	}
	if nextRunAt.Valid {
		tm := time.UnixMilli(nextRunAt.Int64)
		t.NextRunAt = &tm
	}
	if lastRunAt.Valid {
		tm := time.UnixMilli(lastRunAt.Int64)
		t.LastRunAt = &tm
	}
	if lastStatus.Valid {
		t.LastStatus = lastStatus.String
	}

	return &t, nil
}
