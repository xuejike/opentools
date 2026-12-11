package logx

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLevelFilter(t *testing.T) {
	var buf bytes.Buffer
	if err := Init(Options{Level: "warn", Writer: &buf}); err != nil {
		t.Fatal(err)
	}
	Infof("不应出现")
	Warnf("警告 %d", 1)
	out := buf.String()
	if strings.Contains(out, "不应出现") || !strings.Contains(out, "警告 1") {
		t.Fatalf("级别过滤异常: %q", out)
	}
}

func TestJSONAndFile(t *testing.T) {
	var buf bytes.Buffer
	dir := filepath.Join(t.TempDir(), "sub")
	if err := Init(Options{Format: "json", File: filepath.Join(dir, "a.log"), Writer: &buf}); err != nil {
		t.Fatal(err)
	}
	Info("hello", "k", "v")
	_ = Close()
	name := "a-" + time.Now().Format("2006-01-02") + ".log"
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"msg":"hello"`) || !strings.Contains(buf.String(), `"k":"v"`) {
		t.Fatalf("文件或 JSON 输出异常: %q / %q", data, buf.String())
	}
}

func TestDailyRotateAndCleanup(t *testing.T) {
	dir := t.TempDir()
	cur := time.Date(2025, 1, 10, 23, 59, 0, 0, time.Local)

	// 预置一个过期文件、一个未过期文件和一个无关文件
	for _, n := range []string{"app-2025-01-01.log", "app-2025-01-08.log", "other-2025-01-01.log"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	w, err := newDailyWriterAt(filepath.Join(dir, "app.log"), 3, func() time.Time { return cur })
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("day1\n"))

	cur = cur.Add(2 * time.Minute) // 跨到 2025-01-11
	_, _ = w.Write([]byte("day2\n"))
	_ = w.Close()

	for name, want := range map[string]string{
		"app-2025-01-10.log": "day1\n",
		"app-2025-01-11.log": "day2\n",
	} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(b) != want {
			t.Fatalf("%s 内容异常: %q err=%v", name, b, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2025-01-01.log")); err == nil {
		t.Fatal("过期文件未被清理")
	}
	for _, n := range []string{"app-2025-01-08.log", "other-2025-01-01.log"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Fatalf("%s 不应被删除", n)
		}
	}
}
