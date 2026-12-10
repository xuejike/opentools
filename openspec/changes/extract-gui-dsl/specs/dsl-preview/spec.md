## ADDED Requirements

### Requirement: 独立预览工具
`mygo-dsl` 模块 SHALL 提供通用预览命令 `cmd/mygo-dsl-preview`（`preview` 库的薄封装），接受一个或多个 `.mgv` 文件或一个目录，在 mygo 窗口中渲染其视图。该命令 MUST NOT 依赖 openDitto 或任何宿主 ViewModel，MUST NOT 执行任何业务逻辑。

#### Scenario: 预览单个文件
- **WHEN** 运行 `mygo-dsl-preview ui/panel.mgv`
- **THEN** 打开窗口，显示该文件第一个视图的界面

#### Scenario: 预览目录
- **WHEN** 运行 `mygo-dsl-preview ./ui`
- **THEN** 加载目录下全部 `.mgv`，初始显示第一个视图

#### Scenario: 指定视图与尺寸
- **WHEN** 运行 `mygo-dsl-preview ./ui --view settings --size 680x480 --theme dark`
- **THEN** 窗口内容区为 680x480，显示 `settings` 视图，使用暗色主题

#### Scenario: 视图不存在
- **WHEN** `--view nosuch` 且文件内没有该视图
- **THEN** 工具以非零退出码退出，并列出可用视图名

#### Scenario: 无依赖
- **WHEN** 检查预览命令的 import 与依赖
- **THEN** 不含 `openditto/` 包，不含任何 ViewModel 类型

### Requirement: 热更新
预览工具 SHALL 监听模板文件与被引用的静态资源（SVG、PNG、JPG），变化后自动重新加载并刷新窗口，事件 SHALL 做防抖。监听 SHALL 针对目录而非单个文件，以兼容"写临时文件再重命名"的保存方式。

#### Scenario: 修改样式即时生效
- **WHEN** 预览运行中，用户把模板里的 `gap="12"` 改成 `gap="24"` 并保存
- **THEN** 在 1 秒内窗口刷新，子项间距变为 24，窗口不关闭

#### Scenario: 修改资源即时生效
- **WHEN** 被引用的 `icons/search.svg` 被修改并保存
- **THEN** 窗口内该图标随之更新

#### Scenario: 重命名式保存
- **WHEN** 编辑器通过写临时文件再重命名的方式保存模板
- **THEN** 同样触发重载

#### Scenario: 连续保存防抖
- **WHEN** 100ms 内连续触发 5 次文件事件
- **THEN** 只执行一次重载

#### Scenario: 新增视图
- **WHEN** 目录模式下新增一个 `.mgv` 文件
- **THEN** 其视图出现在可切换的视图列表中

### Requirement: 重载失败不中断预览
重载失败（语法错误、未知组件、属性错误、资源缺失）时，预览工具 SHALL 保留上一次成功渲染的界面，并在窗口顶部叠加错误条，列出全部错误的 `文件:行:列: 信息`。错误修复并重载成功后，错误条 SHALL 自动消失。工具 MUST NOT 因模板错误退出或崩溃。

#### Scenario: 写错标签
- **WHEN** 用户保存了含 `<colum>` 的模板
- **THEN** 窗口仍显示上一次的界面，顶部出现错误条，含行列与"未知组件 colum"

#### Scenario: 多个错误
- **WHEN** 保存后的文件含三处错误
- **THEN** 错误条列出这三处

#### Scenario: 修复后恢复
- **WHEN** 用户修复错误并保存
- **THEN** 错误条消失，界面更新为新内容

#### Scenario: 首次加载就失败
- **WHEN** 启动时模板就有错误，没有上一次成功的界面
- **THEN** 窗口显示错误条与空白内容区，工具继续监听等待修复

### Requirement: 宽松模式加载
预览工具 SHALL 使用宽松模式加载：不要求 ViewModel 或 Host，保留语法、组件、属性类型、资源路径校验，跳过依赖 ViewModel 的校验（名字存在、`v-model` 类型匹配、动作与函数分类、`toggle` 目标类型）。

#### Scenario: 未注册的名字
- **WHEN** 模板引用 `quickBadge(i)`，预览没有任何 ViewModel
- **THEN** 加载成功，不报"名字不存在"

#### Scenario: 语法错误仍报错
- **WHEN** 模板含 `{{ a + }}`
- **THEN** 宽松模式下同样报语法错误

#### Scenario: 资源缺失仍报错
- **WHEN** `<icon src="./missing.svg">`
- **THEN** 宽松模式下同样报资源不存在

### Requirement: Mock 值解析
预览时所有未解析的标识符 SHALL 解析为 mock 值。mock 值 SHALL 显示为占位文本 `⟨名字⟩`；作为条件时为真；与任何值 `==` 为真、`!=` 为假；参与算术、成员访问、函数与方法调用的结果仍是 mock 值。`t('key')` SHALL 显示 key 本身。

#### Scenario: 文本占位
- **WHEN** `<text>{{ preview(i) }}</text>`
- **THEN** 窗口显示 `⟨preview(i)⟩`，文本宽度、换行、省略号照常生效

#### Scenario: 表达式不中断
- **WHEN** `v-if="settingsTab == 1"` 与 `:gap="theme.space(a + 1)"`
- **THEN** 渲染不出错，条件为真，间距使用 mock 参数的结果

#### Scenario: 翻译 key
- **WHEN** `{{ t('settings.title') }}`
- **THEN** 显示 `settings.title`

### Requirement: 条件、循环与列表的预览行为
`v-if` 与 `:when` 条件含 mock 值时 SHALL 视为真；`v-else` 与 `v-else-if` 分支随之不显示。`v-for` 的集合是 mock 值时 SHALL 渲染 3 次（`--repeat N` 可改），`i` 为 0 到 N-1。`<list>` 的 `source` 是 mock 值时 SHALL 渲染 5 个 `<item>`，第 1 项为选中态；`<empty>` 不显示。

#### Scenario: v-else 默认不显示
- **WHEN** 模板为 `v-if="recording"` 后接 `v-else`，且无 mock 值文件
- **THEN** 只显示 `v-if` 分支

#### Scenario: 循环重复次数
- **WHEN** `v-for="(rule, i) in ignore"`，运行 `--repeat 2`
- **THEN** 子树渲染 2 次，`i` 为 0 和 1

#### Scenario: 列表占位项
- **WHEN** `<list source="clips">` 且无 mock 值文件
- **THEN** 渲染 5 个 `<item>`，第 1 项选中

### Requirement: 可选示例值文件
预览工具 SHALL 支持 `--mock <file.json>`，文件为 JSON 对象，键是模板里使用的名字，值覆盖对应 mock 值。mock 文件 MUST 只含静态值，MUST NOT 含表达式或代码。不认识的键 SHALL 被忽略并在状态区提示。mock 文件变化 SHALL 同样触发热更新。

#### Scenario: 切换到另一个分支
- **WHEN** mock 文件为 `{"recording": false}`
- **THEN** `v-if="recording"` 分支隐藏，`v-else` 分支显示

#### Scenario: 列表示例数据
- **WHEN** mock 文件为 `{"clips": [{"preview": "示例 1"}, {"preview": "示例 2"}]}`
- **THEN** `<list source="clips">` 渲染 2 项，`{{ item.preview }}` 显示对应文本

#### Scenario: 空列表
- **WHEN** mock 文件为 `{"clips": []}`
- **THEN** 渲染 `<empty>` 子树

#### Scenario: 无效 JSON
- **WHEN** mock 文件不是合法 JSON
- **THEN** 错误条显示解析错误，界面保持上一次的内容

#### Scenario: 未知键
- **WHEN** mock 文件含模板里不存在的键 `foo`
- **THEN** 忽略该键，状态区提示 `foo` 未被使用

### Requirement: 事件不执行
预览中 `@click`、`@change`、`@submit`、`<shortcuts>` MUST NOT 执行任何动作。事件触发时 SHALL 在状态区记录"事件: 动作调用"，用于确认点击目标。`v-model` 控件 SHALL 使用预览内存里的临时值，使其可输入、可切换，以便查看交互样式；这些值 MUST NOT 持久化。

#### Scenario: 点击只记录
- **WHEN** 用户点击 `<button @click="removeIgnore(i)">`（`i` 为 1）
- **THEN** 状态区记录 `click: removeIgnore(1)`，不执行任何其他逻辑

#### Scenario: 输入框可输入
- **WHEN** `<text-input v-model="query">`，用户输入 "abc"
- **THEN** 输入框显示 "abc"，其他引用 `query` 的文本同步显示

#### Scenario: 重载保留临时值
- **WHEN** 输入框里已输入 "abc"，模板被保存并重载
- **THEN** 输入框仍显示 "abc"

#### Scenario: 重启不保留
- **WHEN** 关闭并重新启动预览工具
- **THEN** 临时值回到默认

### Requirement: 未注册自定义组件占位
预览中遇到未注册的自定义组件（如通用命令预览含 `<recorder />` 的模板）SHALL 绘制虚线占位框，显示标签名与已求值的属性，并 SHALL 保留其 `width`、`height`、`grow` 等布局属性，使整体布局可信。

#### Scenario: 占位框
- **WHEN** 模板含 `<recorder grow="1" height="32" />`
- **THEN** 窗口里出现一个占满剩余宽度、高 32 的虚线框，内显示 `recorder`

### Requirement: 预览窗口操作
预览窗口 SHALL 支持快捷键：`F5` 手动重载、`Ctrl+D` 切换亮暗主题、`Ctrl+]` 与 `Ctrl+[` 切换视图、`Ctrl+B` 显示或隐藏各节点边框。

#### Scenario: 切换主题
- **WHEN** 按 `Ctrl+D`
- **THEN** 界面在亮色与暗色主题间切换，不重新加载文件

#### Scenario: 切换视图
- **WHEN** 文件含 `panel` 与 `settings` 两个视图，当前是 `panel`，按 `Ctrl+]`
- **THEN** 显示 `settings`

#### Scenario: 节点边框
- **WHEN** 按 `Ctrl+B`
- **THEN** 每个组件节点显示描边，再按一次隐藏

#### Scenario: 手动重载
- **WHEN** 按 `F5`
- **THEN** 立即重新加载全部文件

### Requirement: 预览与真实渲染一致
预览工具 SHALL 使用与应用相同的渲染器，仅替换标识符解析器（`MockResolver`）。同一模板在预览与真实运行中，对相同的值 SHALL 产生相同的布局与样式。

#### Scenario: 同值同样式
- **WHEN** 用测试把一个 ViewModel 的字段值与 mock 文件设为相同
- **THEN** 两者渲染出的节点树结构、尺寸、样式一致

### Requirement: 预览作为库
`mygo-dsl` SHALL 导出包 `github.com/xuejike/mygo-dsl/preview`，提供 `preview.Run(opts...)`，使项目能编写自己的预览入口。选项 SHALL 包含 `WithDir`、`WithProvide`、`WithSize`、`WithMock`，全部可选，且 `preview.Run()` 无参数 SHALL 可运行（目录取当前目录下的 `ui` 或当前目录）。库 MUST NOT 引用 openDitto 或任何 ViewModel。通用命令 MUST 仅是对 `preview.Run` 的封装。

#### Scenario: 最短入口
- **WHEN** 项目写 `func main() { preview.Run() }` 并在含 `ui/` 的目录运行
- **THEN** 窗口显示 `ui/` 下的第一个视图

#### Scenario: 导入组件包即可
- **WHEN** 项目预览入口 `import _ "openditto/internal/uicomp"`（组件在 `init()` 中全局注册），并调用 `preview.Run()`
- **THEN** 模板里的 `<recorder />` 不再画占位框，而是渲染真实组件，无需向预览传入组件

#### Scenario: 提供假依赖
- **WHEN** 组件有依赖字段 `Thumbs ThumbSource`，预览入口写 `preview.WithProvide(fakeThumbs{})`
- **THEN** 渲染时 `Thumbs` 指向该假实现

#### Scenario: 列出组件
- **WHEN** 预览入口以 `--components` 参数运行
- **THEN** 打印当前已注册的全部组件（标签、属性、事件、是否容器）后退出，不打开窗口

#### Scenario: 命令行参数共用
- **WHEN** 项目入口运行时附带 `--view settings --theme dark`
- **THEN** 与通用命令行为一致

#### Scenario: 与应用共用同一注册表
- **WHEN** 应用与预览入口导入同一个组件包
- **THEN** 两者看到的标签、属性、事件完全一致

### Requirement: 预览运行真实自定义组件
预览中，已全局注册（其包被预览入口导入）的自定义组件 SHALL 运行其真实 `Render`，属性为模板求值结果（含 mock 值）。组件的 `On*` 事件回调字段 SHALL 被替换为只记录的空函数：组件调用回调时，状态区记录"事件(参数)"，MUST NOT 触达任何业务逻辑。

#### Scenario: 真实绘制
- **WHEN** 模板含 `<recorder height="32" />` 且 `Recorder` 已注册
- **THEN** 窗口里显示 `Recorder.Render` 绘制的内容，高度为 32

#### Scenario: 事件只记录
- **WHEN** 组件调用 `OnDone("Ctrl+A")`
- **THEN** 状态区记录 `done("Ctrl+A")`，不调用任何 ViewModel 方法

#### Scenario: 属性来自 mock
- **WHEN** 模板写 `<thumbnail :id="item.id" size="34" />`，`item.id` 是 mock 值
- **THEN** 组件收到的 `Id` 取 mock 值的零值（`int64` 为 0），不崩溃

### Requirement: 自定义组件的预览兜底
预览中，组件的宿主依赖字段在没有 `WithProvide` 时为 nil。预览 SHALL 在组件的 `Render` panic 时捕获，在该位置绘制红色虚线框并显示错误信息，其余界面照常渲染，进程 MUST NOT 退出。组件 MAY 实现 `RenderPreview(c *ui.Context)`，存在时预览 SHALL 调用它而不是 `Render`。

#### Scenario: 依赖为空导致 panic
- **WHEN** `Thumbnail.Render` 访问 `t.app.thumbs`，而预览中 `app` 为 nil
- **THEN** 该位置显示红色虚线框与 panic 信息，窗口其他部分正常

#### Scenario: 同一错误不刷屏
- **WHEN** 同一组件每帧 panic
- **THEN** 错误信息只在状态区记录一次

#### Scenario: 提供 RenderPreview
- **WHEN** 组件实现了 `RenderPreview`
- **THEN** 预览调用它绘制，应用真实运行时仍调用 `Render`

### Requirement: 项目内预览入口运行方式
设计与文档 SHALL 约定：自定义组件放在可被多个 main 包导入的独立包中，在 `init()` 里全局注册；应用与预览入口各用一行空导入引入；预览入口位于项目内带自己 `mygo.json` 的子目录，用 `go tool mygo dev <dir>` 运行。模板与资源变化 SHALL 由预览库热更新（窗口不重启）；组件 Go 代码变化 SHALL 由 `mygo dev` 重建并重新拉起窗口。

#### Scenario: 改模板
- **WHEN** 预览运行中修改 `.mgv`
- **THEN** 窗口不重启，在 1 秒内刷新

#### Scenario: 改组件代码
- **WHEN** 预览运行中修改 `Recorder.Render` 并保存
- **THEN** `mygo dev` 重建并重新启动预览，窗口回到原位置，显示新的绘制结果