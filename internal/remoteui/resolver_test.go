package remoteui

import "testing"

func TestMergePatchSemantics(t *testing.T) {
	r := NewResolver()
	changed := 0
	r.SetOnChange(func() { changed++ })

	mustPatch := func(p string) {
		t.Helper()
		if err := r.ApplyMergePatch([]byte(p)); err != nil {
			t.Fatal(err)
		}
	}
	mustPatch(`{"a":1,"o":{"x":1,"y":2},"list":[1,2,3]}`)
	mustPatch(`{"o":{"y":null,"z":3},"list":[9]}`)

	if v, _ := r.GetVar("a"); v != float64(1) {
		t.Errorf("a = %v", v)
	}
	if v, ok := r.GetVar("o.x"); !ok || v != float64(1) {
		t.Errorf("o.x = %v %v", v, ok)
	}
	if _, ok := r.GetVar("o.y"); ok {
		t.Error("o.y 应被 null 删除")
	}
	if v, _ := r.GetVar("o.z"); v != float64(3) {
		t.Errorf("o.z = %v", v)
	}
	if v, _ := r.GetVar("list"); len(v.([]any)) != 1 {
		t.Errorf("数组应整体替换: %v", v)
	}
	if changed != 2 {
		t.Errorf("变更回调 %d 次, 期望 2", changed)
	}
}

func TestInteractionsAreForwarded(t *testing.T) {
	r := NewResolver()
	var got []Event
	r.SetSender(func(e Event) { got = append(got, e) })

	if err := r.CallAction("remove", []any{float64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := r.SetField("form.title", "hi"); err != nil {
		t.Fatal(err)
	}
	// v-model 本地立即生效，不必等待插件回写
	if v, _ := r.GetVar("form.title"); v != "hi" {
		t.Errorf("本地值 = %v", v)
	}
	if len(got) != 2 || got[0].Kind != "action" || got[0].Name != "remove" || got[1].Kind != "change" || got[1].Value != "hi" {
		t.Errorf("事件 = %+v", got)
	}
}

func TestActionBeforeReadyFails(t *testing.T) {
	if err := NewResolver().CallAction("x", nil); err == nil {
		t.Error("插件未就绪时动作应报错")
	}
}
