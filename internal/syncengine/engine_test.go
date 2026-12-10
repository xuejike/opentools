package syncengine

import (
	"context"
	"testing"
)

func TestHLC(t *testing.T) {
	hlc := NewHLC()
	
	// 测试 Now
	ts1 := hlc.Now()
	ts2 := hlc.Now()
	
	if !ts2.After(ts1) {
		t.Error("ts2 should be after ts1")
	}
	
	// 测试 Update
	remote := Timestamp{Physical: ts1.Physical + 1000, Counter: 5}
	ts3 := hlc.Update(remote)
	
	if !ts3.After(remote) {
		t.Error("ts3 should be after remote")
	}
}

func TestTimestamp(t *testing.T) {
	ts1 := Timestamp{Physical: 1000, Counter: 0}
	ts2 := Timestamp{Physical: 1000, Counter: 1}
	ts3 := Timestamp{Physical: 1001, Counter: 0}
	
	// 测试 Compare
	if ts1.Compare(ts2) >= 0 {
		t.Error("ts1 should be less than ts2")
	}
	if ts2.Compare(ts1) <= 0 {
		t.Error("ts2 should be greater than ts1")
	}
	if ts1.Compare(ts3) >= 0 {
		t.Error("ts1 should be less than ts3")
	}
	
	// 测试 Before/After
	if !ts1.Before(ts2) {
		t.Error("ts1 should be before ts2")
	}
	if !ts3.After(ts1) {
		t.Error("ts3 should be after ts1")
	}
	
	// 测试 Encode/Decode
	encoded := ts2.Encode()
	decoded, err := DecodeTimestamp(encoded)
	if err != nil {
		t.Fatalf("DecodeTimestamp failed: %v", err)
	}
	if decoded.Physical != ts2.Physical || decoded.Counter != ts2.Counter {
		t.Errorf("decoded timestamp mismatch: got %v, want %v", decoded, ts2)
	}
}

func TestLog(t *testing.T) {
	log := NewLog()
	
	// 追加变更
	change1 := &Change{
		ID:        "1",
		DeviceID:  "device1",
		Seq:       1,
		Timestamp: Timestamp{Physical: 1000, Counter: 0},
		Op:        "set",
		Key:       "key1",
		Value:     "value1",
	}
	log.Append(change1)
	
	// 测试 GetLatest
	latest, ok := log.GetLatest("key1")
	if !ok {
		t.Fatal("key1 not found")
	}
	if latest.Value != "value1" {
		t.Errorf("expected value1, got %v", latest.Value)
	}
	
	// 追加更多变更
	change2 := &Change{
		ID:        "2",
		DeviceID:  "device1",
		Seq:       2,
		Timestamp: Timestamp{Physical: 1001, Counter: 0},
		Op:        "set",
		Key:       "key1",
		Value:     "value2",
	}
	log.Append(change2)
	
	// 测试 GetLatest 返回最新
	latest, _ = log.GetLatest("key1")
	if latest.Value != "value2" {
		t.Errorf("expected value2, got %v", latest.Value)
	}
	
	// 测试 GetDeviceSeq
	seq := log.GetDeviceSeq("device1")
	if seq != 2 {
		t.Errorf("expected seq 2, got %d", seq)
	}
	
	// 测试 GetSince
	changes := log.GetSince("device2", 0)
	if len(changes) != 2 {
		t.Errorf("expected 2 changes, got %d", len(changes))
	}
	
	// 测试 Len
	if log.Len() != 2 {
		t.Errorf("expected length 2, got %d", log.Len())
	}
}

func TestHead(t *testing.T) {
	head := NewHead()
	
	// 更新时间戳
	ts1 := Timestamp{Physical: 1000, Counter: 0}
	head.Update("device1", ts1)
	
	// 获取时间戳
	got, ok := head.Get("device1")
	if !ok {
		t.Fatal("device1 not found")
	}
	if got.Physical != ts1.Physical {
		t.Errorf("expected physical %d, got %d", ts1.Physical, got.Physical)
	}
	
	// 更新为更晚的时间戳
	ts2 := Timestamp{Physical: 2000, Counter: 0}
	head.Update("device1", ts2)
	
	got, _ = head.Get("device1")
	if got.Physical != ts2.Physical {
		t.Errorf("expected physical %d after update, got %d", ts2.Physical, got.Physical)
	}
	
	// 测试 Merge
	other := NewHead()
	other.Update("device2", Timestamp{Physical: 3000, Counter: 0})
	
	head.Merge(other)
	
	all := head.GetAll()
	if len(all) != 2 {
		t.Errorf("expected 2 devices, got %d", len(all))
	}
}

func TestConflictStore(t *testing.T) {
	store := NewConflictStore()
	
	// 添加冲突
	conflict := &Conflict{
		Key: "key1",
		Local: &Change{ID: "1", Value: "local"},
		Remote: &Change{ID: "2", Value: "remote"},
	}
	store.Add(conflict)
	
	// 获取所有冲突
	conflicts := store.GetAll()
	if len(conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(conflicts))
	}
	
	// 解决冲突
	err := store.Resolve("key1", "local")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	
	// 检查解决状态
	conflicts = store.GetAll()
	if conflicts[0].Resolution != "local" {
		t.Errorf("expected resolution 'local', got '%s'", conflicts[0].Resolution)
	}
	if conflicts[0].ResolvedAt == nil {
		t.Error("ResolvedAt should be set")
	}
}

func TestMemoryRemote(t *testing.T) {
	remote := NewMemoryRemote()
	ctx := context.Background()
	
	// 测试 Probe
	err := remote.Probe(ctx)
	if err != nil {
		t.Fatalf("Probe failed: %v", err)
	}
	
	// 测试 Put
	err = remote.Put(ctx, "key1", []byte("value1"))
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	
	// 测试 Get
	data, err := remote.Get(ctx, "key1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if string(data) != "value1" {
		t.Errorf("expected 'value1', got '%s'", string(data))
	}
	
	// 测试 List
	keys, err := remote.List(ctx, "")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(keys))
	}
	
	// 测试 Delete
	err = remote.Delete(ctx, "key1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	// 测试 Get 不存在的键
	_, err = remote.Get(ctx, "key1")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestSnapshotStore(t *testing.T) {
	store := NewSnapshotStore(3)
	
	// 保存快照
	for i := 0; i < 5; i++ {
		store.Save(&Snapshot{
			Version:   i,
			Timestamp: Timestamp{Physical: int64(i * 1000)},
			State:     map[string]interface{}{"version": i},
		})
	}
	
	// 测试数量限制
	all := store.GetAll()
	if len(all) != 3 {
		t.Errorf("expected 3 snapshots, got %d", len(all))
	}
	
	// 测试获取最新
	latest, ok := store.GetLatest()
	if !ok {
		t.Fatal("latest snapshot not found")
	}
	if latest.Version != 4 {
		t.Errorf("expected version 4, got %d", latest.Version)
	}
}

func TestScheduler(t *testing.T) {
	scheduler := NewScheduler(10)
	
	// 测试初始状态
	if scheduler.IsRunning() {
		t.Error("should not be running initially")
	}
	
	// 启动
	scheduler.Start(func() error { return nil })
	if !scheduler.IsRunning() {
		t.Error("should be running after Start")
	}
	
	// 测试间隔
	if scheduler.GetInterval() != 10 {
		t.Errorf("expected interval 10, got %d", scheduler.GetInterval())
	}
	
	// 测试失败退避
	scheduler.OnFailure()
	if scheduler.GetInterval() != 20 {
		t.Errorf("expected interval 20 after failure, got %d", scheduler.GetInterval())
	}
	
	// 测试成功重置
	scheduler.OnSuccess()
	if scheduler.GetInterval() != 10 {
		t.Errorf("expected interval 10 after success, got %d", scheduler.GetInterval())
	}
	
	// 停止
	scheduler.Stop()
	if scheduler.IsRunning() {
		t.Error("should not be running after Stop")
	}
}
