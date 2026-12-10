## ADDED Requirements

### Requirement: 界面由 DSL 描述
openDitto 的快捷面板、列表行、设置页（通用、快捷键、忽略规则三个 tab）SHALL 由 `.mgv` 模板描述，并通过 `go:embed` 内嵌进二进制。`main.go` MUST NOT 再直接调用 `ui.Column`、`ui.Row`、`components.*` 构建这些界面（自定义组件除外）。

#### Scenario: main.go 不含布局调用
- **WHEN** 在 `openDitto/main.go` 中搜索 `ui.Column(`、`ui.Row(`、`components.Tabs(`
- **THEN** 只在自定义组件实现中出现，`view`、`settingsView` 等已不存在

#### Scenario: 单文件分发
- **WHEN** 执行 `go tool mygo build`
- **THEN** 产物不依赖外部 `.mgv` 文件即可显示面板与设置页

### Requirement: 面板行为不变
迁移后快捷面板 SHALL 保持：搜索框与虚拟化列表、方向键移动、Shift+方向键多选、Enter 粘贴、Cmd+Enter 纯文本粘贴、Delete 删除、Cmd+P 置顶、Cmd+T 标签编辑、Esc 逐级退出（多选、搜索词、关闭面板）、快速粘贴数字徽标、空态与搜索空态文案、页脚提示。

#### Scenario: 方向键与回贴
- **WHEN** 面板有 3 条历史，用户按两次向下键后按 Enter
- **THEN** 第 3 条被回贴，与迁移前一致

#### Scenario: Esc 分级
- **WHEN** 处于多选态且搜索框有内容，用户按 Esc
- **THEN** 先退出多选；再按 Esc 清空搜索词；再按 Esc 关闭面板

#### Scenario: 标签编辑态屏蔽
- **WHEN** 处于标签编辑态，用户按 Delete
- **THEN** 不删除所选条目

#### Scenario: 选中行样式
- **WHEN** 条目为当前选中项
- **THEN** 行背景为强调色 0.85 透明度，文字为强调文字色；多选范围内非光标行背景为强调色 0.30 透明度

### Requirement: 设置页行为不变
迁移后设置页 SHALL 保持：三个 tab 内容独立滚动；通用页含语言分段选择、历史容量、开机自启、恢复剪贴板、自动检查更新开关（点击标签可切换）、检查更新、清空历史；快捷键页含主热键与 10 个快速粘贴槽位的修改与停用；忽略规则页含说明、规则列表、删除、新增。

#### Scenario: 点击标签切换开关
- **WHEN** 用户点击"开机自启"文字标签
- **THEN** 开关状态切换，并触发 `applyLogin`

#### Scenario: 录制热键
- **WHEN** 用户点击主热键的"修改"并按下新组合
- **THEN** 进入录制态，显示实时组合，按下后走原有注册与错误提示流程

#### Scenario: 删除忽略规则
- **WHEN** 忽略规则有 3 条，用户点击第 2 条的删除
- **THEN** 第 2 条被删除，无障碍名为"删除第 2 项"对应文案

### Requirement: 业务逻辑不进入 DSL
剪贴板监听、存储、回贴、更新检查、热键注册 SHALL 保留在 Go 中，DSL 只通过动作与函数调用它们。

#### Scenario: DSL 无业务代码
- **WHEN** 审阅 `.mgv` 模板
- **THEN** 其中不含任何存储、网络、系统调用逻辑，仅有布局、样式、绑定、动作引用，没有函数定义或脚本

### Requirement: 回归测试
迁移后 openDitto 现有测试（`main_test.go`、`quick_test.go`、`multiselect_test.go`、`settings_tab_test.go`、`perf_test.go`、`badge_test.go`、`lang_test.go`、`login_test.go`、`m2_test.go`、`version_test.go` 及 `internal/` 下测试）SHALL 全部通过。测试中对已删除绘制方法的直接调用 MAY 改为通过 DSL 渲染入口。

#### Scenario: 全量测试
- **WHEN** 在 `openDitto/` 执行 `go test ./...`
- **THEN** 全部通过

#### Scenario: 性能不退化
- **WHEN** 运行 `perf_test.go`
- **THEN** 面板帧耗时不高于迁移前基线的 1.2 倍
