package uitest

import "testing"

// TestParseInspectVersion 验证 schema 版本校验与清晰中文错误
func TestParseInspectVersion(t *testing.T) {
	good := `{"version":1,"views":[{"name":"demo","root":{"tag":"column"}}]}`
	res, err := ParseInspect([]byte(good))
	if err != nil {
		t.Fatalf("合法 inspect 应解析成功: %v", err)
	}
	if len(res.Views) != 1 || res.Views[0].Root.Tag != "column" {
		t.Errorf("解析结果错误: %+v", res)
	}

	bad := `{"version":99,"views":[]}`
	_, err = ParseInspect([]byte(bad))
	if err == nil {
		t.Fatalf("版本不匹配应报错")
	}
	// 错误信息应包含双方版本与升级提示
	for _, want := range []string{"v99", "v1", "升级"} {
		if !containsStr(err.Error(), want) {
			t.Errorf("错误信息缺 %q: %s", want, err.Error())
		}
	}
}

// TestInspectViewAndWalk 验证视图查找与深度优先遍历
func TestInspectViewAndWalk(t *testing.T) {
	src := `{"version":1,"views":[{"name":"demo","root":{"tag":"column","children":[
		{"tag":"text","text":"标题"},
		{"tag":"row","children":[{"tag":"text","text":"子"}]}
	]}}]}`
	res, err := ParseInspect([]byte(src))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	v, ok := res.View("demo")
	if !ok {
		t.Fatalf("应找到视图 demo")
	}
	if _, ok := res.View("nope"); ok {
		t.Errorf("不存在的视图不应找到")
	}

	var tags []string
	v.Root.Walk(func(n *InspectNode) bool {
		tags = append(tags, n.Tag)
		return true
	})
	want := []string{"column", "text", "row", "text"}
	if len(tags) != len(want) {
		t.Fatalf("遍历节点数 = %d, 期望 %d", len(tags), len(want))
	}
	for i := range want {
		if tags[i] != want[i] {
			t.Errorf("遍历顺序[%d] = %s, 期望 %s", i, tags[i], want[i])
		}
	}

	// 返回 false 跳过子树
	var count int
	v.Root.Walk(func(n *InspectNode) bool {
		count++
		return n.Tag != "row"
	})
	if count != 3 { // column, text, row（row 的子被跳过）
		t.Errorf("跳过子树后节点数 = %d, 期望 3", count)
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
