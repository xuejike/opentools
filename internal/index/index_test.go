package index

import (
	"testing"

	"github.com/xuejike/opentools/internal/store"
)

func BenchmarkSearch(b *testing.B) {
	// 创建测试数据
	db := setupTestDB(b)
	idx := NewIndexer(db)

	// 添加测试应用
	apps := []*store.App{
		{Path: "C:\\app1.exe", Name: "微信", PinyinFull: "weixin", PinyinFirst: "wx"},
		{Path: "C:\\app2.exe", Name: "Google Chrome", PinyinFull: "", PinyinFirst: ""},
		{Path: "C:\\app3.exe", Name: "Visual Studio Code", PinyinFull: "", PinyinFirst: ""},
		{Path: "C:\\app4.exe", Name: "记事本", PinyinFull: "jishiben", PinyinFirst: "jsb"},
	}
	db.SaveApps(apps)
	idx.Load()

	b.Run("empty_query", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			idx.Search("")
		}
	})

	b.Run("prefix_match", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			idx.Search("Google")
		}
	})

	b.Run("pinyin_match", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			idx.Search("wx")
		}
	})

	b.Run("subsequence", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			idx.Search("vsc")
		}
	})
}

func BenchmarkIndexer_Load(b *testing.B) {
	db := setupTestDB(b)
	idx := NewIndexer(db)

	// 添加大量测试应用
	apps := make([]*store.App, 1000)
	for i := range apps {
		apps[i] = &store.App{
			Path:        "C:\\app" + string(rune('0'+i%10)) + ".exe",
			Name:        "App " + string(rune('A'+i%26)),
			PinyinFull:  "pinyin",
			PinyinFirst: "py",
		}
	}
	db.SaveApps(apps)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx.Load()
	}
}

func setupTestDB(b *testing.B) *store.DB {
	b.Helper()
	// 使用内存数据库进行测试
	db, err := store.OpenTest()
	if err != nil {
		b.Fatalf("创建测试数据库失败: %v", err)
	}
	b.Cleanup(func() { db.Close() })
	return db
}
