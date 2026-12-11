package uitest

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadDesignSpec 读取真实导出产物，验证结构与查找
func TestLoadDesignSpec(t *testing.T) {
	spec, err := LoadDesignSpec(filepath.Join("testdata", "design-spec.json"))
	if err != nil {
		t.Fatalf("加载设计规格失败: %v", err)
	}
	if spec.Version != DesignSpecSchemaVersion {
		t.Errorf("版本 = %d", spec.Version)
	}
	if len(spec.Artboards) != 20 {
		t.Errorf("画板数 = %d, 期望 20", len(spec.Artboards))
	}

	a, ok := spec.Artboard("08 JSON 工具", "light")
	if !ok {
		t.Fatalf("应找到 JSON 工具亮色画板")
	}
	if a.Root == nil || a.Width <= 0 || a.Height <= 0 {
		t.Errorf("画板几何错误: %+v", a)
	}

	// 根节点坐标应为画板相对 0,0
	if a.Root.X != 0 || a.Root.Y != 0 {
		t.Errorf("根节点画板相对坐标应为 0,0, 实际 %v,%v", a.Root.X, a.Root.Y)
	}

	// 遍历统计文本节点，且内容非空
	texts := 0
	a.Root.Walk(func(n *DesignNode) bool {
		if n.Type == "text" {
			texts++
			if n.Content.Plain() == "" {
				t.Errorf("文本节点 %s 内容为空", n.ID)
			}
		}
		return true
	})
	if texts == 0 {
		t.Errorf("应含文本节点")
	}

	// Find 根 id
	if a.Root.Find(a.Root.ID) == nil {
		t.Errorf("Find 应能找到根节点")
	}
}

// TestDesignSpecVersionMismatch 版本不匹配报中文错误
func TestDesignSpecVersionMismatch(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(p, []byte(`{"version":42,"artboards":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadDesignSpec(p)
	if err == nil {
		t.Fatalf("版本不匹配应报错")
	}
	if !containsStr(err.Error(), "v42") || !containsStr(err.Error(), "export-design-spec") {
		t.Errorf("错误信息应含版本与重导出提示: %s", err)
	}
}
