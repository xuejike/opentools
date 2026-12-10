## ADDED Requirements

### Requirement: 托盘常驻
应用 SHALL 在启动后只显示托盘图标，不显示主窗口；托盘菜单 MUST 包含“打开面板”“设置”“退出”。

#### Scenario: 启动
- **WHEN** 用户启动应用
- **THEN** 托盘出现图标，没有可见窗口，进程占用的 CPU 在空闲时接近 0%

#### Scenario: 退出
- **WHEN** 用户点击托盘菜单“退出”
- **THEN** 进程释放全局快捷键并退出

### Requirement: 全局快捷键呼出面板
应用 SHALL 注册全局快捷键，默认 `Alt+Space`，用户 MAY 在设置中修改。快捷键触发时，面板 MUST 切换显示与隐藏，显示时输入框获得焦点。

#### Scenario: 呼出
- **WHEN** 面板隐藏时用户按下 `Alt+Space`
- **THEN** 面板在 50 ms 内显示并聚焦输入框

#### Scenario: 注册失败
- **WHEN** 默认快捷键已被其他程序占用
- **THEN** 应用显示提示并打开设置页的快捷键项，不退出

#### Scenario: 修改快捷键
- **WHEN** 用户在设置中改成 `Ctrl+Space` 并确认
- **THEN** 旧快捷键被注销，新快捷键立即生效，并保存到 `store`

### Requirement: 面板生命周期
面板 SHALL 在失去焦点或按 `Esc` 时隐藏；隐藏时 MUST 清空输入并保留窗口实例。

#### Scenario: 失去焦点
- **WHEN** 面板可见时用户点击其他窗口
- **THEN** 面板隐藏，下次呼出输入框为空

#### Scenario: Esc
- **WHEN** 输入框有内容时用户按 `Esc`
- **THEN** 第一次清空输入，输入已空时再按则隐藏面板
