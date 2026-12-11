## Context

- 设计稿：`docs/UI.op`（由 `docs/UI.fig` 导入，8 页 20 画板，含亮/暗主题）。已验证 OpenPencil CLI v0.7.6 的数据能力：
  - `op layout --file` 输出**已解析**的几何（`fill_container` 等已算成实际值），但为画布绝对坐标；
  - `op get --file --id` 无需运行实例即可读取节点详情：相对坐标、`fill`（solid hex）、字体（fontFamily/fontSize/fontWeight/lineHeight）、自动布局规则（layout/gap/padding/justifyContent/alignItems）、文本 `content`；
  - `op vars`/`op themes` 为空——颜色直接写在节点 fill 上，不走变量；
  - CLI 无图片导出命令；`op read-nodes` 需要运行实例（避开，用 `op get`）。
- 实现侧：`.mgv` 模板（mygo-dsl，go.mod replace 指向 `../mygo-dsl`）+ Go ViewModel。mygo-dsl 公开 API（`dsl.Load/Document`）不暴露完整模板树，`internal/parser` 不可跨仓库导入；已有 `cmd/mygo-dsl` CLI 与 `cmd/mygo-dsl-preview` 预览器（`--theme/--mock` 为预留参数）。
- 渲染宿主 MyGo v0.11.1 提供 `Window.CapturePage() ([]byte, error)`：直接返回渲染内容的 PNG，不含窗口装饰，不受焦点/遮挡影响。
- 现有 `internal/uitest`：裸 RGB 欧氏距离逐像素比对 + 系统全屏截图占位 + 设计稿自比较的占位测试，均需替换/升级。

## Goals / Non-Goals

**Goals:**

- 自动输出**节点级**差异清单：布局（偏移/尺寸/结构缺失）与配色（期望 hex → 实际 hex，ΔE 值）。
- 静态验证 headless 可跑、确定性结果，可进 CI 做门禁。
- 运行时验证基于内容截图（CapturePage），摆脱系统截图的环境依赖。
- 报告三形态：JSON（机器判定）、Markdown（PR 摘要）、HTML（人眼审查）。

**Non-Goals:**

- 不追求像素级 100% 一致（字体渲染差异天然存在）；不比对字形形状。
- 不自动修改模板或设计稿；不做回归基线管理（`--update` 模式留待后续）。
- 本期不做渲染后精确布局 dump（组件实际 bounds），运行时布局差异用像素聚类近似。

## Decisions

### D1：设计规格 = `op layout` + `op get` 按 id 合并，Node 脚本导出

`op layout` 给解析后的几何，`op get` 给颜色/字体/布局规则，两者按节点 id 合并，坐标减画板原点转相对值，按画板拆分输出 `internal/uitest/testdata/design-spec.json`。导出脚本用 Node（`scripts/export-design-spec.mjs`），因为 op 本身是 Node CLI，JSON 处理与子进程调用最自然。
**实测修正**：`op layout` 对 `fill_container` 节点输出的是百分比 100 而非像素值，无法直接采用；`op get` 的子节点坐标已是父相对且位置已解析。因此规格以 `op get` 树为主（坐标自顶向下累计为画板相对值），`fill_container` 由脚本按父节点自动布局规则解析（主轴剩余空间均分、交叉轴取父内容盒），`op layout` 用作位置/数值尺寸的交叉校验（偏差 >0.5px 记警告）。
**备选**：只用 `op layout`（缺颜色且 fill 为百分比，否决）；Go exec 调 op（可行但 JSON 胶水代码更多，否决）。

### D2：实现侧静态树 = mygo-dsl CLI 新增 `inspect --json`

在 `../mygo-dsl` 的 `cmd/mygo-dsl` 增加 `inspect` 子命令：加载 `.mgv` 后导出模板树 JSON（tag、id、props 原始值、文本字面量、children）。opentools 消费 JSON，不耦合 Go 内部类型。
**备选**：在 opentools 重写 `.mgv` 解析器（与上游演进脱节，否决）；给 `dsl.Document` 加公开树 API（可行，但 CLI JSON 边界更稳定、跨仓库版本容忍度更高，作为后续演进方向）。

### D3：运行时截图 = 预览器 `--capture/--exit` + `CapturePage`

`mygo-dsl-preview` 增加 `--capture <path> --exit`：加载模板 → 窗口尺寸设为画板尺寸 → 等待渲染稳定 → `CapturePage()` → 落盘 → 退出。同时补齐预留的 `--theme/--mock`（`--theme light|dark` 经 `Context.SetTheme` 应用基础主题，模板自身 `theme` 优先；`--mock` 读 JSON 对象注入 `MockResolver`）。
**实测结论**：`CapturePage()` 返回**逻辑像素（DIP）**，不含窗口装饰。默认 `--size` 是窗口外框尺寸，内容区会扣除边框/标题栏（本机 150% DPI 下约 -16/-39）；截图模式改用 `Window.SetContentSize(w,h)` 将内容区精确设为 `--size`，并关闭 auto-height 自适应，实测 400×300 请求得到 400×300 PNG。因此**无需 DPI 归一化缩放**，截图尺寸即画板尺寸。渲染稳定判定采用固定延时（默认 500ms，`--settle` 可调）+ 截图前再留 100ms 等待 `SetContentSize` 生效；`CapturePage` 内部会在主线程重渲染最新帧，可安全从协程调用。
**既有 bug 修复**：mygo v0.11.1 要求窗口在 `App.WhenReady` 内创建，原预览器在 `Run` 中直接 `NewWindow` 会 panic，已重构。
**备选**：系统截图（现有 `screenshot.go`，受焦点/DPI/装饰干扰，否决）；离屏渲染 API（MyGo 未提供，否决）。

### D4：配色判定 = CIEDE2000 ΔE，分级阈值

静态与运行时统一用 ΔE2000：ΔE<2 通过（人眼不可辨）、2≤ΔE<5 警告、ΔE≥5 失败。纯 Go 实现，无第三方依赖，单测覆盖标准色对。
**备选**：RGB 欧氏距离（现有实现，感知不均匀、抗锯齿误报多，否决）。

### D5：运行时颜色采样 = 设计 bbox 区域主色提取

以设计节点 bbox 为采样区（布局大体对齐的前提下）：背景色取区域颜色直方图众数（剔除抗锯齿边缘像素）；文本色取与背景反差最大的色簇。采样结果与 fill 做 ΔE 比对。布局严重错位时采样会失真——此时像素聚类（D6）会先报出布局差异，报告中注明采样可信度。

### D6：像素比对升级 = pixelmatch 式算法 + 差异聚类

移植 pixelmatch 核心（YIQ 感知色差 + 抗锯齿像素邻域判定），保持 `VisualComparator` 现有 API 兼容；差异像素按网格连通域聚类成包围盒，输出"差异集中区域"，作为运行时布局差异的近似信号。整体差异率门禁默认 ≤0.5%，动态内容用现有 `AddIgnoreRegion` 遮罩。

### D7：节点匹配 = 映射表优先，文本锚点次之，IoU 兜底

1. 显式映射文件（设计节点 id/名称 ↔ 模板组件 id），人工维护、可增量补全；
2. text 节点用 `content` 与模板文本字面量精确匹配（最可靠的自动锚点）；
3. 类型 + 几何 IoU 贪心匹配兜底。未匹配的设计节点报"缺失"，未匹配的实现组件报"多余"（动态列表项除外）。

### D8：验证入口与 CI

Go 侧入口放 `internal/uitest`（测试形态）+ `scripts/visual-test.bat/sh` 一键脚本；CI 用 GitHub Actions `windows-latest`（MyGo GUI 需要交互式桌面），失败时上传 HTML/JSON 报告为 artifact。静态检查不依赖 GUI，可单独在任意 runner 跑。

### D9：设计基准图 = design-spec.json 的确定性 Go 渲染

像素兜底与 HTML 报告底图需要设计基准 PNG。实测 `op start --web` 因安装版缺 Nitro 构建产物不可用，CLI 无图片导出。决定用 Go 按 design-spec.json 渲染参考图（`RenderDesign`）：frame/rectangle 画填充（含 alpha/圆角/描边），text 用系统字体近似绘制（Inter 未安装，Latin 回退 Segoe UI、CJK 回退微软雅黑，粗体用对应 bold 字体）。
**像素门禁语义**：比对时按设计文本节点 bbox（外扩 2px）自动遮罩字形区域——符合 Non-Goal"不比字形"，门禁 ≤0.5% 只考核结构/配色像素；文本存在性与颜色由静态文本锚点 + 区域采样（D5）覆盖。参考图同时作为 HTML 报告（6.3）的设计底图。
**备选**：Playwright + op web（缺构建产物，否决）；Figma 手动导出（人工依赖、设计变更需重导，否决）；桌面版 GUI 自动导出（脆弱，否决）。

## Risks / Trade-offs

- [跨仓库依赖：mygo-dsl 需接受 inspect/capture 扩展] → 扩展均为只读/旁路能力，不改渲染路径；参照 `mygo-dsl-plugin-ui-support` 的协作先例；opentools 侧对 JSON 输出做 schema 校验，版本不匹配时报清晰错误。
- [CapturePage 返回物理像素，DPI 不确定] → 已实测为逻辑像素（DIP）；截图模式用 `SetContentSize` 使内容区精确等于画板尺寸，无需缩放（见 D3）。
- [字体渲染差异（Inter vs 系统字体）造成误报] → 抗锯齿感知比对 + ΔE 分级 + 忽略区域；文本节点只比颜色不比字形。
- [设计稿与实现的展示数据不一致（mock 数据 vs 设计示例）] → `--mock` 提供与设计稿一致的示例数据；文本锚点匹配失败时降级为几何匹配并在报告标注。
- [bbox 采样在布局错位时失真] → 报告联动像素聚类结果，布局差异优先呈现，颜色采样标注可信度。
- [CI GUI 渲染不稳定] → 静态检查作为基础门禁（headless）；运行时截图测试失败可重试一次，仍失败则上传诊断截图。

## Migration Plan

1. 先落地纯数据与静态部分（导出脚本、ΔE、inspect 消费、静态比对），不动现有测试；
2. mygo-dsl 扩展合入后，替换 `screenshot.go` 的系统截图路径为预览器截图，激活真实比对测试；
3. 现有 `visual_test.go` 保持通过（API 兼容），占位的 `integration_test.go` 自比较用例替换为真实设计对照；
4. 回滚：各步骤独立，验证入口是新增脚本/测试，关闭 CI workflow 即回到现状。

## Open Questions

- ~~mygo-dsl 预览器"渲染稳定"的判定信号~~：已确认无帧回调可用，采用固定延时（`--settle`，默认 500ms）+ `CapturePage` 主线程重渲染最新帧兜底（见 D3）。
- ~~设计基准 PNG（用于 HTML 报告底图与像素兜底）来源~~：已确认 op web 缺构建产物不可用，采用 design-spec.json 确定性 Go 渲染，像素比对遮罩文本字形区域（见 D9）。
- 精确布局 dump（组件实际 bounds）是否值得在 mygo-dsl 后续版本提供，作为 D6 近似方案的升级。