# openTools

[uTools](https://u.tools) 的开源、纯 Go 实现：全局快捷键呼出输入框，输入关键字即可启动应用、调用插件、处理文本和文件。

## 特性

- **纯 Go、零 cgo**：基于 [MyGo](https://github.com/egoist/mygo) 原生 UI（GPU 渲染，无 WebView、无 Electron）
- **低资源占用**：常驻内存 ≤ 40 MB，快捷键到面板可见 ≤ 50 ms
- **拼音搜索**：支持中文拼音全拼、首字母、前缀、子串匹配
- **插件系统**：基于 [wazero](https://wazero.io)（纯 Go WASM 运行时），沙箱隔离
- **开源**：MIT 协议

## 快速开始

### 构建

```bash
# 安装依赖
go mod download

# 开发模式运行
go tool mygo dev

# 构建 Windows 安装包
go tool mygo build -windows -out build
```

### 使用

1. 启动应用后，托盘会出现图标
2. 按 `Alt+Space`（默认）呼出面板
3. 输入关键字搜索应用
4. 按 `Enter` 启动选中的应用
5. 按 `Esc` 关闭面板

### 快捷键

| 快捷键 | 功能 |
|---|---|
| `Alt+Space` | 呼出/隐藏面板 |
| `↑` / `↓` | 选择上/下一项 |
| `Enter` | 启动选中的应用 |
| `Esc` | 清空输入 / 关闭面板 |
| `Ctrl+Q` | 退出应用 |

## 项目结构

```
opentools/
├─ cmd/opentools/        主程序入口
├─ internal/
│  ├─ shell/             托盘、快捷键、面板窗口
│  ├─ core/              核心路由与匹配
│  ├─ index/             应用索引与搜索
│  └─ store/             SQLite 存储
├─ docs/                 设计文档
├─ openspec/             OpenSpec 变更规范
├─ benchmarks/           基准测试基线
└─ scripts/              工具脚本
```

## 开发

### 运行测试

```bash
go test ./...
```

### 基准测试

```bash
go test -bench=. -benchmem ./...
```

### CI

GitHub Actions 会自动运行：
- `go vet` 代码检查
- `go test` 单元测试
- 基准测试回归检查（超过 20% 失败）
- Windows 安装包构建

## 里程碑

| 里程碑 | 内容 | 状态 |
|---|---|---|
| M1 启动器 | 托盘、快捷键、面板、应用搜索 | 🚧 进行中 |
| M2 插件内核 | WASM 运行时、插件 ABI、SDK | 计划中 |
| M3 DSL 界面 | 插件界面、后台插件、同步 | 计划中 |
| M4 生态 | 插件市场、签名 | 计划中 |
| M5 扩展 | macOS/Linux、截图/OCR | 计划中 |

## 许可证

MIT License
