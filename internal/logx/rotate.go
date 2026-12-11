package logx

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// dailyWriter 按自然日切割日志文件的写入器。
// 文件名形如 <name>-2006-01-02<ext>，例如 app.log 对应 app-2025-01-31.log。
type dailyWriter struct {
	mu   sync.Mutex
	dir  string
	name string // 不含扩展名的基础名
	ext  string // 扩展名（含点）
	keep int    // 保留天数，<=0 表示不清理
	now  func() time.Time
	day  string // 当前文件对应日期
	file *os.File
}

// newDailyWriter 根据基础路径创建按日切割写入器。
func newDailyWriter(path string, keepDays int) (*dailyWriter, error) {
	return newDailyWriterAt(path, keepDays, time.Now)
}

// newDailyWriterAt 与 newDailyWriter 相同，但可注入时钟（便于测试）。
func newDailyWriterAt(path string, keepDays int, now func() time.Time) (*dailyWriter, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	w := &dailyWriter{
		dir:  dir,
		name: strings.TrimSuffix(base, ext),
		ext:  ext,
		keep: keepDays,
		now:  now,
	}
	if err := w.rotate(); err != nil {
		return nil, err
	}
	return w, nil
}

// Write 写入日志；跨日时自动切换到新文件。
func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.now().Format("2006-01-02") != w.day {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	return w.file.Write(p)
}

// Close 关闭当前日志文件。
func (w *dailyWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

// rotate 打开当天文件并清理过期文件，调用方需持有锁（初始化时除外）。
func (w *dailyWriter) rotate() error {
	t := w.now()
	day := t.Format("2006-01-02")
	f, err := os.OpenFile(filepath.Join(w.dir, w.name+"-"+day+w.ext),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if w.file != nil {
		_ = w.file.Close()
	}
	w.file, w.day = f, day
	w.cleanup(t)
	return nil
}

// cleanup 删除超过保留天数、且文件名符合本写入器命名规则的旧日志。
func (w *dailyWriter) cleanup(now time.Time) {
	if w.keep <= 0 {
		return
	}
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	// 以当天零点为基准，早于该日期 keep 天之前的文件视为过期。
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	limit := today.AddDate(0, 0, -w.keep)
	prefix := w.name + "-"
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, prefix) || !strings.HasSuffix(n, w.ext) {
			continue
		}
		ds := strings.TrimSuffix(strings.TrimPrefix(n, prefix), w.ext)
		d, err := time.ParseInLocation("2006-01-02", ds, now.Location())
		if err != nil {
			continue
		}
		if d.Before(limit) {
			_ = os.Remove(filepath.Join(w.dir, n))
		}
	}
}
