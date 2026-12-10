## ADDED Requirements

### Requirement: 安装对话框
安装对话框 SHALL 列出所有权限；高风险权限（`clipboard.watch`、`input.paste`、`shell`）MUST 单独高亮；声明了后台事件的插件 MUST 单独提示“常驻后台”。

#### Scenario: 剪贴板历史
- **WHEN** 安装声明了 `clipboard.watch` 与 `input.paste` 的插件
- **THEN** 对话框高亮这两项并说明其含义，同时提示常驻后台

### Requirement: 设置页管理
设置页 SHALL 展示每个插件的权限并允许逐项撤销；插件详情页 MUST 常驻显示高风险权限。

#### Scenario: 撤销监听
- **WHEN** 用户在设置里撤销某插件的 `clipboard.watch`
- **THEN** 该插件不再收到 `clipboard.change`

### Requirement: 界面欺骗防护
插件窗口标题栏 SHALL 固定显示插件名与图标，插件 MUST NOT 修改；授权对话框与系统设置 MUST 由宿主绘制，不使用插件模板。

#### Scenario: 插件试图伪造
- **WHEN** 插件模板绘制类似授权对话框的内容
- **THEN** 标题栏仍显示插件名，真实的授权对话框只由宿主弹出
