# 19 开发者控制台开发方案（基于 OpenPencil 设计稿）

状态：草案 v2.1（2026-12-12）。v2.0 变更：明确产品定位——**面向第三方插件开发者的调试工具**，形态改为 wasm 插件。v2.1 变更：**市场收录与官方签名密钥未就绪**，分发采用两步走——先内置 wasm 内嵌（dev 门控），市场就绪后迁移为官方签名可安装插件，插件代码不变。
设计稿来源：OpenPencil 文档 `UI` → 页面「05 开发者控制台」（经 openpencil MCP 逐层读取）。
关联文档：[11 dev 模式](11-dev-mode.md)、[12 本地开发工作流](12-local-dev-workflow.md)、[17 内置插件 WASM 化](17-builtin-as-wasm.md)、[07 权限与安全](07-security.md)、[18 插件 UI 总方案](18-plugin-ui-dev-plan.md)。
OpenSpec：`openspec/changes/ot-dev-console/`。

## 1. 定位与形态

**用户**：第三方插件开发者。在 `otp dev` 开发闭环中，用它观察自己插件的调用时间线、编辑状态树、模拟触发、注入故障、录制场景。

**形态**：wasm 插件 `com.opentools.devconsole`，与第三方插件同一条加载链路。**分两步走**：

| 阶段 | 分发 | 特权授予路径 | 前提 |
|---|---|---|---|
| **现在：内置内嵌** | `go:embed` 进主程序（`scripts/buildbuiltin` 产物），仅开发者模式开启时登记加载 | 内置插件特权自动授予（17 §4.3，`grantedBy:"system"`，必需项锁定） | 无，现有基础设施即可 |
| **将来：市场安装** | 官方签名 `.otp`，市场收录，开发者按需安装 | 官方密钥列表签名校验（17 §4.3 已预留该通道） | 市场收录流程 + 官方密钥就绪 |

两阶段**插件代码完全一致**（三件套如下），迁移只改来源（Origin）与授予路径，不改 ABI、不改模板、不改处理器：

```
plugins/devconsole/
├── plugin.json        # 权限 host.dev.*（特权）+ db（自身设置/录制存储）
├── templates/*.mgv    # 控制台界面（现有 console.mgv 迁移）
├── wasm/main.go       # wasmrt 注册处理器
└── 纯逻辑包           # 过滤/聚合/状态树模型/等价命令生成/录制器（可脱离宿主单测）
```

选择该形态的理由：

1. **权限模型已支持**：17 号文档 §4.3 规定 `host.*` 特权权限可授予内置插件或官方签名插件。当前走内置通道，无需等市场；将来走签名通道，无需改模型。
2. **发布版不含调试入口**（11 号文档 §3）：内置产物仅在「设置 → 开发者」开启后登记加载，普通用户看不到入口；可选用构建标签在正式发行包中彻底排除产物（见 §9）。宿主保留 dev 通道能力（`otp dev` 必需）。
3. **崩溃隔离**：控制台自身崩溃/超时只终止自己的实例，不影响宿主与被调试插件。
4. **独立演进**：插件三件套结构使其随时可切市场分发；同时是 SDK 与特权插件机制的示范样板。

**安全边界（三道闸）**：

| 闸 | 机制 |
|---|---|
| 开发者模式总开关 | 「设置 → 开发者」未开启时，宿主不登记控制台实例、不启用 `host.dev.*`，不接受 dev IPC |
| 只作用于 dev 实例 | `host.dev.*` 全部方法只允许操作 `OriginDev` 插件与 `dev/<插件ID>/` 数据目录；对已安装生产插件一律拒绝 |
| 来源可信 | 现阶段：内嵌即宿主信任（17 §3.1，不做 ed25519 校验）；市场阶段：官方签名校验失败拒绝安装。第三方清单声明 `host.dev.*` 在登记时一律拒绝（现有规则） |

控制台自身豁免故障注入（`host.dev.fault.*` 只作用于目标 dev 插件），避免"调试器把自己调试死"。

## 2. 设计规格（从画板提取）

设计稿两个画板（均为暗色，1100×680）：

| 画板 | 节点 ID | 内容 |
|---|---|---|
| 控制台 · 时间线 | `1717683234:708` | 顶栏 + 标签页 + 过滤栏 + 时间线列表（739px）+ 详情面板（360px） |
| 控制台 · 状态树 + 模拟器 | `1717683234:830` | 顶栏 + 标签页 + 状态树（400px，可编辑）+ 模拟器（699px：触发表单/快捷触发/故障注入） |

### 2.1 结构尺寸

```
窗口 1100×680，背景 #16171B，边框 #2E3036，圆角 + 阴影
├─ 顶栏 44px（#1C1D22，padding 10/16，gap 12）
│   terminal 图标 16（#8AB4FF）+ 标题 13px bold
│   + 插件选择 pill（#262830，list-checks 图标 #A78BFA + 插件 ID 12px + chevron-down）
│   + 连接徽章（#1F3A2B 底，圆点 7×7 #34D399，"native · 已连接" 11px medium #6EE7B7）
│   + spacer + "热重载 1.2 s 前 · 内存 6.4 / 64 MB"（11px #9CA3AF）
│   + 录制按钮（#262830，circle-dot #F87171 + "录制" 12px）
├─ 标签栏 35px（#1C1D22）：时间线 | 状态树 / 模拟器 | 权限 | 资源 | 数据库 | 日志
│   选中态：1px #3B82F6 描边 + 文字 #8AB4FF medium；未选中 #9CA3AF
├─ 分隔线 1px #2E3036
├─ [时间线页] 过滤栏 44px：搜索框 260×28（#202228）+ 过滤 chips（全部/事件/ot.* 调用/错误）
│   主体 556px = 列表 739px + 竖分隔 + 详情 360px（#1A1B20，padding 16）
└─ [状态树页] 主体 600px = 状态树 400px + 竖分隔 + 模拟器 699px（padding 16）
```

### 2.2 暗色 token

| 语义 | 色值 |
|---|---|
| 窗口背景 / 面板背景 | `#16171B` / `#1C1D22` |
| 详情区 / 表头背景 | `#1A1B20` |
| 输入框 / 卡片背景 | `#202228` |
| 按钮 / 控件背景 | `#262830`，边框 `#3A3D46` |
| 边框 / 分隔线 | `#2E3036` |
| 标题 / 正文 / 次级 / 弱化 | `#F3F4F6` / `#E5E7EB` / `#9CA3AF` / `#6B7280` |
| 主色 / 亮蓝文本 | `#3B82F6` / `#8AB4FF` |
| 连接徽章 | 底 `#1F3A2B`、点 `#34D399`、字 `#6EE7B7` |
| 录制 / 错误文本 | `#F87171` / `#FCA5A5` |
| 警告文本 | `#FCD34D` |
| 时间线选中行 | `#232A3D` |
| 状态树补丁高亮行 | `#22301F` |
| 状态树键名 / 数组下标 / 数字值 | `#8AB4FF` / `#A5B4FC` / `#FCD34D` |
| 可编辑值框 | 底 `#262830` + 1px `#3B82F6` 描边 |
| 开关 | 开 `#3B82F6` / 关 `#3A3D46`（38×22） |

### 2.3 时间线类型徽章（设计稿实例归纳）

| 类型 | 徽章底色 | 行文本色 | 示例 |
|---|---|---|---|
| enter / action | `#26324D` | `#E5E7EB`（选中 `#F3F4F6`） | `enter code=todo`、`action add` |
| db.* | `#2A2440` | `#E5E7EB` | `db.query select * from todo` |
| state_set | `#1F3A2B` | `#E5E7EB` | `state_set items(3), query` |
| 错误（permission_denied 等） | `#3A2326` | `#FCA5A5` | `net.fetch permission_denied (net:api.example.com)` |
| 超预算警告 | `#3A3320` | `#FCD34D`（耗时同色） | `action sync 耗时超过 100 ms 预算 · 142 ms` |

行高 31–33px；时间列 12px `#9CA3AF`（`10:21:03.120` 毫秒精度）；耗时列右对齐；表头 27px（时间/类型/方法 / 事件/耗时，11px `#6B7280`）。

### 2.4 详情面板（选中 `action add` 示例）

- 标题 `action add` 13px bold；元信息 `10:21:07.804 · 模拟触发（otp emit）· 3.4 ms` 11px `#9CA3AF` —— **含触发来源标注**。
- 参数 JSON 块：`#202228` 圆角卡片 padding 12，格式化多行，花括号 `#8AB4FF`、键值 `#E5E7EB`，12px 等宽。
- 「关联调用」12px medium `#9CA3AF`，条目如 `→ db.exec 1.1 ms 权限 db ✓`、`→ state_set 影响键：items, query`（12px `#E5E7EB`）。

### 2.5 状态树（可直接编辑）

- 头部：`状态树（可直接编辑）` 13px bold + 右侧 `高亮 = 最近一次补丁` 11px。
- 卡片 `#1C1D22` 圆角 padding 12，节点行高 21–26px：
  - 对象/数组节点：chevron-down/right 12px + 键名 `#8AB4FF` + `:` `#6B7280` + 值摘要（`Array(3)`）；
  - 标量节点：键 + 值（数字 `#FCD34D`）；**值是可编辑框**（`#262830` + `#3B82F6` 描边）；
  - 数组元素：下标 `[0]` `#A5B4FC` + 单行摘要 `id: 1, title: "写设计文档", done: false`；
  - 最近补丁行整行高亮 `#22301F`。
- 底部说明：`修改后等价于用户操作的 v-model，会投递 change 事件给插件。` 11px。

### 2.6 模拟器

1. **模拟触发**卡片（`#1C1D22`，padding 14）：三行表单，label 12px `#9CA3AF` + 控件 561×30（`#262830`）：
   - 类型：下拉（`enter（文本指令）`、search、action、change、files、img、window、clipboard、shortcut、timer…对应 11 号文档 §4.1）
   - 功能：下拉（该插件的 feature/cmd 列表）
   - 文本：输入框
   - 底部：`等价命令：otp emit enter --code todo --text "tq 北京"`（11px `#6B7280`，实时生成）+ **触发**按钮（`#3B82F6`，69×30）。
2. **快捷触发** chips（`#262830`，高 28，可换行）：剪贴板变化 / 面板显示 / 隐藏 / 切换暗色主题 / 切换英文 / 触发快捷键。
3. **故障注入**卡片：4 个开关行（label 12px + switch 38×22）：
   - 拒绝权限 `net:api.example.com`（示例为开）
   - `net.fetch` 超时
   - 内存上限收紧到 8 MB
   - 事件风暴（每秒 1000 次）

## 3. 现状盘点

| 资产 | 位置 | 状态 |
|---|---|---|
| ViewModel（6 面板 + 录制开关） | `plugins/devconsole/viewmodel.go` | native 骨架完整；关联调用、快捷触发等多处 stub；**需 wasm 化重写** |
| 事件通道（Event / RingBuffer） | `plugins/devconsole/channel.go` | 已实现有测试；**留在宿主**作数据通道，无数据源接它 |
| 录制器（Scenario / Step / 固定时钟） | `plugins/devconsole/recorder.go` | 已实现有测试；纯逻辑，**迁入插件 wasm 侧** |
| 控制台模板 | `plugins/devconsole/ui/console.mgv` | 243 行覆盖 6 标签页；迁至 `templates/` 并按 §2 对齐 |
| dev 宿主（热重载、dev 权限） | `plugins/devhost/devhost.go` | fsnotify 已有；`waitDebugger` TODO；未接 shell |
| `otp emit` | `cmd/otp/internal/emit/emit.go` | **空壳**：只打印，TODO 未实现 |
| 分发器 dev 钩子 | `internal/plugin/host` | **不存在**（grep Hook/OnCall 无结果） |
| 控制台入口 / `host.dev.*` | shell / 宿主 API | **不存在** |
| 官方签名基础设施 | `internal/signing` | 已有代码；**官方密钥列表与市场收录流程未就绪**（已确认），分发先走内置通道 |

> ⚠️ OpenSpec `ot-dev-console/tasks.md` 中 1.1/1.2（dev 钩子与通道对接）、2.x 已勾选，但代码核查表明钩子与接线并未落地，勾选状态失真。本方案第一阶段补齐并回改 tasks。

## 4. 差距清单（设计稿 vs 现有实现）

| # | 差距 | 现状 | 目标 |
|---|---|---|---|
| G1 | **端到端接线** | 无入口、无数据源、无 host.dev.* | 安装控制台插件 + 开启开发者模式后，时间线有真实调用/事件流 |
| G2 | 顶栏 | 插件选择静态行；内存整数 MB；热重载 HH:MM | 插件下拉切换；`6.4 / 64 MB` 一位小数；`热重载 1.2 s 前` 相对时间；连接徽章绿 pill（native/wasm · 已连接/断开） |
| G3 | 标签页 | 「状态树」独立标签 | 合并为「状态树 / 模拟器」单标签，左右双栏 |
| G4 | 时间线行 | badge 通用 variant；无超预算警告 | §2.3 类型色表；>100ms 预算行黄色 + 文案；选中行 `#232A3D` |
| G5 | 过滤 chips | 全部/调用/事件/错误/状态 | 全部/事件/ot.* 调用/错误（错误红字）；搜索支持 `耗时 > 10ms` 语法 |
| G6 | 详情面板 | `%+v` 打印；关联调用 stub | JSON 格式化着色；元信息含触发来源；关联调用真实数据（correlationID 串联） |
| G7 | 状态树 | 只读平铺文本行 | 值可编辑（提交 → change 事件）；展开/收起；`Array(n)`；补丁高亮 `#22301F`；键/下标/数字分色 |
| G8 | 模拟器 | 单行输入 + 发送 | 类型/功能/文本三级表单 + 等价 `otp emit` 命令实时预览 + 触发 |
| G9 | 快捷触发 | stub（count=0） | 5 个 chips 真实投递 |
| G10 | 故障注入 | 按钮列表（slow/error/disconnect/oom） | 4 个开关行（拒绝权限/net 超时/内存 8MB/事件风暴），只作用于目标 dev 实例 |
| G11 | 录制 | 仅布尔切换 | 录制中红点常亮；停止导出场景文件（recorder 迁入插件，导出经宿主保存能力） |
| G12 | 其余 4 标签页 | 资源/数据库是占位文本 | 无画板，按 11 号文档 §3 补齐，样式统一 token |
| G13 | **插件化**（v2 新增） | native Go 模块，无 plugin.json | wasm 插件三件套 + `host.dev.*` 权限声明 + 内置登记 dev 门控（市场签名分发待基础设施就绪后迁移） |

## 5. 架构与数据流

```
┌─ 宿主（发布版即具备 dev 通道，无控制台 UI）──────────────┐
│ 设置→开发者模式 总开关                                   │
│   ├─ DevHook（挂 Dispatcher，仅 dev 实例）               │
│   │    └─ RingBuffer(1000) + correlationID + origin     │
│   ├─ host.dev.* 方法（特权，dev 门控，只认 OriginDev）    │
│   ├─ devhost：fsnotify 热重载、故障注入执行体             │
│   └─ 命名管道 IPC（仅当前用户）◀── otp dev / otp emit    │
└──────────────▲──────────────────────────────────────────┘
               │ opentools.call（host.dev.*）/ ot_on_event
┌──────────────┴─────────────┐
│ com.opentools.devconsole    │  内置内嵌（go:embed），dev 门控登记
│ wasm：过滤/聚合/状态树模型/  │  memoryMB 64，崩溃隔离
│      等价命令/录制器         │  豁免故障注入
│ templates/console.mgv       │  市场就绪后切官方签名分发，代码不变
└────────────────────────────┘
```

### 5.1 宿主新增特权方法（`host.dev.*`，不改 ABI）

按 17 号文档 §4.4 流程：`internal/plugin/host/` 新增 `devapi`，权限表登记 `host.dev.*`（高风险、特权，内置或官方签名可获），控制台 `plugin.json` 声明。

| 方法 | 用途 | 备注 |
|---|---|---|
| `host.dev.status` | 开发者模式/dev 连接状态、控制台自身豁免标记 | 未开启时其余方法返回 `dev_disabled` |
| `host.dev.plugins.list` | 当前 dev 插件列表（顶栏下拉数据源） | 只列 OriginDev |
| `host.dev.timeline.poll` | 按游标批量拉取时间线（含关联调用聚合） | 宿主缓冲，插件 10Hz 批量拉；风暴下不逐条跨界 |
| `host.dev.state.get` | 目标插件状态树快照 | |
| `host.dev.state.set` | 编辑回注：投递 change 事件（与 v-model 同路径） | |
| `host.dev.emit` | 模拟触发（enter/search/action/change/clipboard/…） | 与 `otp emit` 同一入口，origin=`console` |
| `host.dev.fault.toggle` | 故障注入开关（拒绝权限/net 超时/内存收紧/事件风暴） | 只作用目标 dev 插件；控制台豁免 |
| `host.dev.perms.list` / `revoke` | 权限页：dev 插件权限逐项开关 | 仅 dev 实例的 permstore |
| `host.dev.db.query` | 只读 SQL（dev 插件私有库） | 拒绝写语句 |
| `host.dev.stats` / `host.dev.logs` | 内存/耗时 P95、日志流 | |
| `host.dev.reload` | 手动热重载目标插件 | 复用 devhost |
| `host.dev.export` | 场景文件导出（宿主保存对话框/落盘） | 录制能力在插件，落盘在宿主 |

事件推送复用 `ot_on_event`：宿主向控制台实例推 `dev.timeline` 摘要（节流），详情仍走 poll，避免 1000/s 逐条序列化。

### 5.2 关键设计点

1. **correlationID 串联**：一次 enter/action 产生一个 ID，期间宿主调用、state_set 都携带 → 详情「关联调用」「影响键」由宿主聚合好再给插件，插件不做跨事件 join。
2. **触发来源**：事件带 `origin`（`real`/`console`/`otp emit`），详情元信息直接展示。
3. **状态编辑回注**：插件 `host.dev.state.set` → 宿主向目标插件投递 change → 目标 state_set → DevHook 记补丁键 → 控制台拉快照并高亮 `#22301F`。
4. **故障注入执行体在宿主**：拒绝权限 → dev permstore.Revoke；net 超时 → net 方法包装层 delay/error；内存收紧 → 重建实例改 memoryMB；事件风暴 → devhost 定时器 1000/s 投递。
5. **控制台自身限额**：memoryMB 64、单次调用 3s 超时照常适用；时间线渲染状态只保留过滤后的可见窗口（虚拟化），1000 条全量在宿主侧。
6. **未开启开发者模式**：控制台实例不登记（内置产物在但不可见）；市场阶段安装后未开启时，所有 `host.dev.*` 返回 `dev_disabled`，界面显示引导页（如何开启 + otp dev 文档链接）。

## 6. 任务分解

### 阶段 1 · 宿主 dev 通道（P0，阻塞一切）

- [ ] W1 Dispatcher DevHook：correlationID/origin、调用/事件/state_set/日志/内存记录 → RingBuffer；仅 dev 模式注册。单测：钩子计数、关联聚合。
- [ ] W2 `host.dev.*` 方法表（§5.1）+ 权限表登记（高风险特权）+ dev 门控 + OriginDev 校验。单测：生产插件拒绝、未开启拒绝、只读 SQL 拒绝写。
- [ ] W3 命名管道 IPC + `otp emit` 真实实现（与 11 号文档 §4.1 语法对齐）；`host.dev.emit` 与 IPC 同一入口。
- [ ] W4 devhost 接入 shell：热重载耗时/内存上报、「设置 → 开发者」开关、dev 插件注册表。
- 验收：headless 夹具下 `otp emit enter --code todo --text "tq 北京"` 产生带 origin 的时间线记录；对生产插件调用 `host.dev.*` 一律拒绝。

### 阶段 2 · 控制台插件化（P0）

- [ ] P1 `plugins/devconsole` 改三件套：plugin.json（`host.dev.*` + db）、wasm/main.go（wasmrt 处理器）、templates/console.mgv；channel.go 留宿主（迁 `internal/devchannel` 或 host/devapi），recorder/过滤/聚合/状态树模型迁纯逻辑包。
- [ ] P2 状态契约：`ui.state`/`ui.actions` 声明（§7），pluginruntime 端到端一致性测试。
- [ ] P3 时间线传输：10Hz 批量 poll + ot_on_event 摘要节流；事件风暴 1000/s 压测不卡死、不超内存。
- [ ] P4 内置登记与门控：`buildbuiltin` 产物内嵌；PluginLoader 仅在开发者模式开启时登记控制台（内置特权自动授予、必需项锁定）；`OT_BUILTIN_DIR` 可覆盖调试；`otp dev` 输出控制台开启指引。
- [ ] P5 （**暂缓，待市场/官方密钥就绪**）官方签名 + 市场收录（09 号文档流程），Origin 从 Builtin 切 Installed，验证特权经签名通道授予；内置产物随之下线。
- 验收：开启开发者模式后控制台可用、关闭后不登记；控制台实例崩溃宿主不受影响；第三方插件清单声明 `host.dev.*` 登记被拒。

### 阶段 3 · 时间线页对齐（P1）

- [ ] T1 类型徽章色表（§2.3）+ 选中行 + 行高列宽按画板。
- [ ] T2 过滤 chips：全部/事件/ot.* 调用/错误；搜索支持 `耗时 > 10ms`。
- [ ] T3 超预算警告行（默认 100ms，阈值待确认 §9）。
- [ ] T4 详情：JSON 格式化着色、元信息含来源、关联调用真实渲染。
- [ ] T5 顶栏：插件下拉、连接徽章、相对热重载时间、一位小数内存、录制态。
- 验收：uitest 截图与画板 `1717683234:708` 比对；构造 permission_denied 与 142ms 慢调用行色一致。

### 阶段 4 · 状态树 + 模拟器页（P1）

- [ ] S1 状态树模型重构：树形（展开/收起、Array(n)、键/下标/数字分色）。
- [ ] S2 值编辑框（蓝描边）提交 → `host.dev.state.set` → change 回注 → 补丁高亮。
- [ ] S3 模拟触发三级表单 + 等价命令实时预览 + 触发。
- [ ] S4 快捷触发 5 chips 真实投递。
- [ ] S5 故障注入 4 开关，状态与宿主实际注入一致；替换旧 slow/error/disconnect/oom。
- 验收：截图与画板 `1717683234:830` 比对；编辑 query 后目标插件收到 change 且树回显高亮；开「拒绝权限」后时间线出现红色 permission_denied。

### 阶段 5 · 收尾（P2）

- [ ] F1 权限页：逐项开关 + 实际调用对照（声明未用/用未声明标红）。
- [ ] F2 资源页：内存当前/峰值对上限、调用次数、最长/P95、SQLite 大小。
- [ ] F3 数据库页：只读表浏览 + 只读 SQL。
- [ ] F4 日志页：级别过滤 + trap/超时/限额说明。
- [ ] F5 录制导出（`host.dev.export`）+ 预览集成（ot-dev-console 4.1）。
- [ ] F6 回改失真的 tasks 勾选；逐画板截图归档（5.1）；文档修订（§9.7）。

## 7. 插件状态契约（plugin.json ui.state / ui.actions）

模板不调用函数，派生值由 wasm 算好写状态：

```
state:
  devEnabled, connectionType("native"|"wasm"), connected
  plugins[], selectedPluginId
  memUsed, memTotal(一位小数), reloadAgo("1.2 s 前")
  activeTab, filterText, activeFilter
  timelineRows[]{time, kind, kindColor, text, textColor, dur, durColor, selected, overBudget}
  detailTitle, detailMeta(含 origin), detailJSON[]{text, color}, relatedCalls[]{text, dur, permOK}
  stateTree[]{key, kind, summary, expanded, editable, editing, value, color, patched, indent}
  simType, simFeature, simText, simCommand(等价命令，派生)
  quickTriggers[], faults[]{id, label, on}
  recording, permRows[], resourceRows[], dbTables[], logRows[]
actions:
  selectPlugin, switchTab, setFilter, selectTimeline,
  toggleStateNode, beginStateEdit, commitStateEdit,
  simTrigger, fireQuickTrigger, toggleFault,
  startRecording, stopRecording, exportScenario,
  revokePerm, reloadPlugin
```

## 8. 测试与验收

1. 单元：宿主 DevHook 聚合/门控/OriginDev 校验；插件侧过滤语法、等价命令生成、状态树模型、录制器（纯逻辑包，脱离宿主）。
2. 集成：headless dev 宿主 + 真实 wasm 示例插件 + 真实 wasm 控制台，回放场景断言时间线序列与关联调用（复用 ottest）。
3. 安全测试：未开启开发者模式全拒绝（实例不登记）；对生产插件全拒绝；第三方清单声明 `host.dev.*` 登记被拒；市场阶段补：非官方签名包安装被拒。
4. 视觉：uitest 对两个画板逐区截图比对（仅暗色）；token 集中为控制台主题常量。
5. 性能：事件风暴 1000/s 下控制台不卡死（宿主缓冲 + 批量 poll + 列表虚拟化）；控制台窗口打开 ≤ 300ms；控制台自身内存 ≤ 64MB。
6. 手工清单：`otp emit` 全类型各一次；4 个故障开关逐个验证；热重载后时间线不丢、状态树保留；控制台崩溃后宿主重载占位页。

## 9. 待确认项

1. **主题策略**：设计稿只有暗色。建议控制台固定暗色（devtools 惯例）；若需随主题，设计补亮色稿。
2. **超预算阈值**：画板示例 100ms（action）。确认统一阈值还是按方法类型分设。
3. **过滤 chips 语义**：建议「事件」=投递给插件的事件（enter/action 等）、「ot.* 调用」=宿主方法调用（db/net/state_set），需确认。
4. **故障注入集合**：按设计 4 项替换现有 4 项，其余经 `otp.dev.json` chaos 提供。
5. **多 dev 插件**：11 号文档「每个 dev 插件一个标签页」与设计稿顶栏下拉不一致，建议按设计稿用下拉，文档同步修订。
6. **发行包排除策略**（v2.1）：内置产物默认随二进制内嵌（仅 dev 门控登记）。是否要求正式发行包用构建标签彻底排除 devconsole 产物（体积 vs 合规「发布版不含调试入口」的口径）？
7. **文档修订**（v2 新增）：`plugins/README.md` 中 devconsole 从第三类（宿主模块）移入第一类（内置 wasm）；11 号文档 §3「宿主提供独立窗口」改为「内置控制台插件提供」；17 号文档特权权限表补充 devconsole 实例。
8. **市场迁移触发条件**（v2.1）：官方密钥列表 + 市场收录流程就绪后启动 P5；迁移验收以「同一份插件代码经签名通道安装后功能等价」为准。

## 10. 里程碑

| 里程碑 | 内容 | 依赖 |
|---|---|---|
| DC-M1 | 阶段 1 宿主 dev 通道（W1–W4） | 无 |
| DC-M2 | 阶段 2 插件化 + 内置门控（P1–P4） | DC-M1 |
| DC-M3 | 阶段 3 时间线对齐（T1–T5） | DC-M2 |
| DC-M4 | 阶段 4 状态树+模拟器（S1–S5） | DC-M2 |
| DC-M5 | 阶段 5 收尾 + 安全/截图验收 | DC-M3/M4 |
| DC-M6 | （暂缓）P5 市场迁移：官方签名 + 收录 + 等价性验收 | 官方密钥/市场就绪 |