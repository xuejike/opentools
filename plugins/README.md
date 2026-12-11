# OpenTools 插件目录

本目录下的每个子目录属于以下三类之一。方案与背景见 [docs/17-builtin-as-wasm.md](../docs/17-builtin-as-wasm.md)。

## 一、内置 wasm 插件（与第三方插件同一条加载路径）

同时有 `plugin.json` 和 `wasm/`（`package main`）的目录。构建后以 wasm 形式内嵌进主程序，
在各自独立的 wasm 实例里运行：崩溃、超时、内存超限只终止该实例，不影响主程序；
所有宿主能力都经 `opentools.call` 并受权限检查。

| 插件 | ID | 说明 | 权限 |
|---|---|---|---|
| clipboard | `com.opentools.clipboard` | 剪贴板历史，数据存插件私有 KV | `db`、`clipboard.read/write/watch` |
| settings | `com.opentools.settings` | 设置界面、插件管理、端到端加密同步（见下） | `db`、`host.settings`、`host.plugins.manage`、`host.data.access`、`net:*`、`timer` |
| jsontool | `com.opentools.jsontool` | JSON 格式化/压缩/校验/修复/树视图 | `clipboard.write` |
| calcpad | `com.opentools.calcpad` | 逐行计算稿纸，十进制精确运算 | `db`、`clipboard.write` |
| scheduler | `com.opentools.scheduler` | 定时任务中心，管理所有插件的定时任务 | `host.timer.manage` |

目录约定：

```
plugins/<name>/
├── plugin.json        # 清单：权限、功能、ui.state / ui.actions（模板可引用的变量与动作）
├── templates/*.mgv    # DSL 模板，不能调用函数，所有派生值由插件写入状态
├── wasm/main.go       # wasm 入口：用 sdk/go/wasmrt 注册处理器（在 init 中）
└── …                  # 纯逻辑包（可脱离宿主单元测试）
```

开发流程：

```bash
go run ./scripts/buildbuiltin     # 编译所有内置 wasm 插件到 internal/builtin/assets/<id>/（不入库）
go test ./internal/pluginruntime  # 端到端：加载真实 wasm，验证状态、权限、崩溃隔离、模板与 ui.state 一致
go build ./cmd/opentools          # 主程序用 go:embed 内嵌上面的产物
```

注意：`internal/builtin/assets/` 下的产物由 `go generate ./internal/builtin/assets` 生成，
**构建主程序前必须先生成**，否则主程序里没有这些内置插件（构建不会失败，启动日志会提示“已登记 0 个”）。

新增内置 wasm 插件：建 `plugins/<name>/`，放上面三样即可，`buildbuiltin` 会自动发现；
不需要改任何 Go 注册代码。插件包不得 import `internal/*`，宿主能力只能通过 `wasmrt.Call`（`buildbuiltin` 会检查并拒绝）。

### settings（设置与同步）

主程序只保留核心能力（设置存储、插件管理、插件数据库、网络代发），设置界面与同步全部在插件里：

| 目录 | 内容 |
|---|---|
| `wasm/` | 入口：通用、快捷键、插件管理、同步页的状态与动作；`transport.go` 把 `net/http` 请求转给宿主 `net.fetch` |
| `syncer/` | 同步引擎：每台设备只写自己的加密快照 `devices/<设备ID>.bin`，读取其他设备后按键合并（HLC 时间戳，最后写入胜出，墓碑保留 30 天）；新设备首次加入时远端已有数据优先 |
| `local/` | 本机数据 ↔ 同步键：`s/<设置键>`（主题、搜索历史、快捷键、插件启用状态；开机启动不同步）、`k/<插件>/<键>`、`t/<插件>/<表>` |
| `remote/` | WebDAV / S3 适配（复用 `sync/webdav`、`sync/s3` 客户端） |

加密：Argon2id（32 MB, t=3）派生密钥 + XChaCha20-Poly1305；远端只有 `meta.json`（盐与口令校验块）和密文快照。

**同步其他插件的数据**：插件在自己的 `plugin.json` 声明可同步的范围，设置插件经特权方法 `host.data.*`（权限 `host.data.access`）读写，只能访问声明范围内的表与 KV 键：

```json
"sync": { "kv": ["sheets"], "tables": ["todos"] }
```

表结构属于插件自身，同步只替换行（整表替换，事务内完成），不建表；KV 可用 `"*"` 表示全部键。目前声明了同步的内置插件：计算稿纸（默认同步）、剪贴板历史（内容敏感，默认不同步）。

设置插件的权限：`db`、`host.settings`、`host.plugins.manage`、`host.data.access`（三个特权权限锁定，不可撤销）以及 `net:*`（同步服务器地址由用户填写，因此不能预先限定域名）。

## 二、仍为 Go 内置的插件

无。主程序不再编译任何插件代码。

## 三、不是运行时插件的模块（宿主侧代码/工具，不 WASM 化）

| 模块 | 性质 | 说明 |
|---|---|---|
| installer | 宿主 UI | 安装确认与授权对话框。按 [07](../docs/07-security.md)，授权界面必须由宿主绘制，不能由插件提供。 |
| devhost | 开发者模式宿主 | 运行在宿主进程内，驱动 wasm 实例，本身不是被加载的插件。 |
| marketplace | 市场客户端 | 同时被 `otp` 命令行使用；其界面部分后续可改为 wasm + `net:<host>` 权限。 |
| pluginui | 旧版插件界面辅助 | 功能已由 `internal/remoteui`（Resolver + 状态补丁）取代，保留仅为兼容，新代码不要使用。 |
| ottest | 插件测试框架 | 给插件作者用的宿主模拟。 |
| uitest | 界面验证工具 | `cmd/uitest` 的实现。 |

## 四、开发者工具插件（`plugins/dev/`）

面向插件开发者的调试与开发工具，以 wasm 插件形式提供（仅 dev 模式登记加载）。详见 [`plugins/dev/README.md`](dev/README.md)。

| 插件 | ID | 说明 | 权限 |
|---|---|---|---|
| devconsole | `com.opentools.devconsole` | 开发者控制台：时间线、状态树编辑、模拟触发、故障注入、录制场景 | `host.dev.*`、`db` |

## 权限速查

权限在 `plugin.json` 的 `permissions` 声明，命名统一为点号形式（`clipboard.read`；旧的 `clipboard:read` 加载时自动规范化）。

- **普通权限**：`db`、`clipboard.read/write/watch`、`net:<host>`、`fs:<scope>`……任何插件可声明，安装时由用户确认，可随时撤销。
- **特权权限**：`host.*` 前缀（如 `host.plugins.manage`），暴露宿主管理能力。只有内置插件能获得；第三方清单声明会在登记时被拒绝。内置插件的特权权限在首次加载时自动授予，必需的权限标记为锁定，用户不能撤销。

向插件暴露更多宿主能力：在 `internal/plugin/host/` 下新增 `MethodSpec{Name, Perm, Handler}` 并注册到分发器，
在需要它的内置插件的 `plugin.json` 里声明对应权限。不需要改 ABI，插件用 `wasmrt.Has("方法名")` 探测，旧宿主返回 `unsupported`。
