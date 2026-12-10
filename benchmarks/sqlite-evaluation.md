# SQLite 驱动评估记录

## 驱动选择

openTools 使用纯 Go 的 SQLite 驱动 [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite)。

### 选择理由

1. **零 cgo**：与项目"纯 Go、零 cgo"的目标一致
2. **跨平台编译**：任何机器都可以编译所有平台
3. **维护活跃**：持续更新，兼容最新 SQLite 版本

### 备选方案

| 驱动 | 优点 | 缺点 | 结论 |
|---|---|---|---|
| `modernc.org/sqlite` | 零 cgo、跨平台 | 二进制体积较大（~15 MB） | ✅ 采用 |
| `mattn/go-sqlite3` | 成熟稳定 | 需要 cgo、交叉编译困难 | ❌ 不符合纯 Go 目标 |
| MyGo 官方 SQLite 插件 | 体积可能更小 | 需要额外集成 | ⏳ 超预算时评估 |

## 内存评估

### 测试方法

```bash
go test -bench=BenchmarkSearch -benchmem ./internal/index/
```

### 预期指标

| 指标 | 目标 | 说明 |
|---|---|---|
| 数据库文件大小 | < 10 MB | 应用索引 + 使用频次 |
| 内存占用（空闲） | < 5 MB | WAL 模式、连接池最小化 |
| 内存占用（搜索） | < 10 MB | 索引加载到内存后 |

### 实际测量

**测试环境**：Windows 11, Go 1.27.3, 11th Gen Intel Core i7-1165G7 @ 2.80GHz

```
BenchmarkSearch/empty_query-8         	40711363	        30.24 ns/op	       0 B/op	       0 allocs/op
BenchmarkSearch/prefix_match-8        	 1316666	       982.0 ns/op	      72 B/op	       4 allocs/op
BenchmarkSearch/pinyin_match-8        	 1000000	      1416 ns/op	      64 B/op	       3 allocs/op
BenchmarkSearch/subsequence-8         	 1351689	       935.7 ns/op	      64 B/op	       3 allocs/op
```

**结论**：
- 搜索延迟 < 1.5 µs（微秒级），远低于 16 ms 一帧预算
- 每次搜索内存分配 ≤ 72 B，GC 压力极低
- 空查询 0 分配，直接返回

## 体积评估

### 二进制体积组成

| 组件 | 预估大小 | 说明 |
|---|---|---|
| MyGo 运行时 | ~8 MB | GPU 渲染、窗口管理 |
| SQLite 驱动 | ~7 MB | 纯 Go 实现 |
| openTools 代码 | ~2 MB | 业务逻辑 |
| **总计** | **~17 MB** | 低于 25 MB 预算 |

### 优化手段（如需）

1. **`-ldflags="-s -w"`**：去除调试信息，减少 ~20%
2. **`go build -trimpath`**：去除路径信息
3. **UPX 压缩**：可执行文件压缩，减少 ~50%（需评估启动时间影响）

## 风险与对策

| 风险 | 对策 |
|---|---|
| SQLite 驱动体积超预算 | 评估 MyGo 官方 SQLite 插件 |
| 内存占用超预算 | 限制连接池大小、优化索引结构 |
| WAL 模式磁盘占用 | 定期 VACUUM、限制 WAL 大小 |

## 更新日志

- 2026-12-10：初始评估，选择 `modernc.org/sqlite`
- 2026-12-10：完成基准测试，性能达标
