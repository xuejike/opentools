## ADDED Requirements

### Requirement: 市场入口与浏览视图
市场插件 SHALL 以关键字（插件市场/市场/marketplace/market）唤起，界面为单模板双视图（browse/detail）。市场未安装时由宿主引导入口负责重装并打开（见 `marketplace-standalone`）。浏览视图 MUST 对照 `UI.fig`「市场 · 浏览」画板：左侧分类栏（发现、工具、开发、翻译 / 语言、图片 / 媒体、效率，分隔线后「已安装」与「可更新」），右侧搜索框、「官方推荐」卡片区与「最近更新」列表；亮暗主题均须实现。「已安装」MUST 显示已安装插件计数，「可更新」MUST 显示待更新数角标（为 0 时隐藏角标）。

#### Scenario: 关键字唤起
- **WHEN** 用户在启动器输入「插件市场」或「marketplace」并回车
- **THEN** 打开市场插件的浏览视图，默认选中「发现」分类

#### Scenario: 分类切换
- **WHEN** 用户点击分类栏中的「开发」
- **THEN** 内容区只显示索引中归类为开发的插件，选中态高亮随点击移动

#### Scenario: 可更新角标
- **WHEN** 后台检查发现 2 个已安装插件有新版本
- **THEN** 「可更新」条目显示数字角标 2，进入后列出这 2 个插件及新版本号

### Requirement: 插件详情视图
详情视图 MUST 对照 `UI.fig`「市场 · 插件详情」画板：返回头、插件头（图标、名称、验证状态徽标、作者 · 插件 ID · 许可证 · 包大小、操作按钮）、标签页（概述 / 权限 / 版本历史）。概述 MUST 展示简介、截图（无截图时占位）与关键字 chips；权限页 MUST 逐项展示权限名称、范围说明与风险等级（低/中/高）；版本历史 MUST 按时间倒序列出版本号、发布日期、变更说明，并标注已撤销版本。已签名且已收录的插件 SHALL 显示「已签名 · 已收录」徽标，未签名或未收录 SHALL 显示「未验证」。「主页」SHALL 打开插件 `homepage`（缺省用 `repository`）；「举报」SHALL 打开索引仓库（GitHub `xuejike/opentools-index`）的 Issue 创建页，由客户端按仓库地址拼接。

#### Scenario: 打开详情
- **WHEN** 用户点击浏览视图中的插件卡片
- **THEN** 切换到详情视图，默认停在「概述」标签页，头部显示该插件的名称、验证徽标与元信息

#### Scenario: 返回浏览
- **WHEN** 用户点击详情页左上角返回
- **THEN** 回到浏览视图，保留之前的分类与搜索词

#### Scenario: 权限风险展示
- **WHEN** 插件声明 `net:wttr.in` 与 `db`
- **THEN** 权限页显示「访问网络 · 仅 wttr.in · 中」与「私有数据库 · 默认授予 · 低」

#### Scenario: 外链跳转
- **WHEN** 用户点击详情页的「主页」或「举报」
- **THEN** 经 `system.open` 在系统浏览器打开对应 URL（主页为插件 homepage/repository，举报为索引仓库的 GitHub Issue 创建页），不在插件内嵌网页

### Requirement: 安装与更新交互
详情与列表中的操作按钮 SHALL 随状态变化：未安装显示「获取」、已安装且最新显示「打开」、有更新显示「更新」、已撤下显示禁用的「已撤下」。点击「获取/更新」MUST 经 `host.plugins.install` / `host.plugins.update` 由宿主执行确认与安装，插件在等待期间显示「安装中」状态；宿主确认对话框由宿主绘制，插件 MUST NOT 自行绘制授权界面。安装成功 SHALL 刷新按钮态与已安装计数；用户取消 SHALL 回到原状态且不残留安装中状态；失败 SHALL 展示宿主返回的错误原因并允许重试。已安装插件的卸载 MUST 经 `host.plugins.uninstall` 并在卸载前向用户确认。

#### Scenario: 安装成功
- **WHEN** 用户点击「获取」并在宿主确认对话框中同意
- **THEN** 安装完成后按钮变为「打开」，「已安装」计数加 1，无需重启应用即可搜索到该插件的关键字

#### Scenario: 用户取消
- **WHEN** 用户在宿主确认对话框中点击取消
- **THEN** 插件收到 `user_cancelled`，按钮恢复「获取」，不产生半安装状态

#### Scenario: 安装失败
- **WHEN** 下载中途网络断开
- **THEN** 宿主回滚，插件显示失败原因与「重试」入口，按钮恢复「获取」

#### Scenario: 一键回退
- **WHEN** 更新后用户在版本历史或已安装视图点击「回退」
- **THEN** 宿主恢复上一版本及其数据，界面版本信息随之更新

#### Scenario: 市场自更新入口
- **WHEN** 市场自身有新版本
- **THEN** 出现在「可更新」列表，点击更新触发 `host.plugins.update`（自身 ID），重载后以新版本呈现且缓存不丢

### Requirement: 状态与动作契约
插件清单 SHALL 声明 `ui.mode: dsl`、模板路径与 `ui.state` / `ui.actions`；模板中引用的每个状态变量与动作 MUST 在清单中声明，且所有派生值由 wasm 写入状态，模板 MUST NOT 调用函数。模板 MUST 通过 `dsl.Check` 校验。

#### Scenario: 清单一致性
- **WHEN** 运行内置插件端到端测试加载市场插件
- **THEN** 模板引用的状态与动作全部在 `ui.state` / `ui.actions` 中声明，`dsl.Check` 通过

#### Scenario: 动作回传
- **WHEN** 用户在模板中触发 `install` 动作并携带插件 ID
- **THEN** wasm 收到 action 事件并调用 `host.plugins.install`，结果经状态补丁反映到界面

### Requirement: 崩溃隔离与能力降级
市场插件实例崩溃、超时或内存超限时，宿主 SHALL 只终止该实例并渲染「插件已停止响应，[重载]」占位页，主程序与其他插件不受影响。插件 SHALL 用 `ot.has` 探测新增的 `host.plugins.install`（旧宿主已有 `host.plugins.list` 等方法，不能以命名空间存在与否判断）；宿主未提供时 MUST 降级为只读浏览（缓存索引仍可浏览搜索），安装类按钮禁用并提示升级宿主。

#### Scenario: 实例崩溃
- **WHEN** 市场插件 wasm 发生 panic
- **THEN** 主程序存活，市场视图显示占位页，点击重载后恢复且缓存数据不丢失

#### Scenario: 旧宿主降级
- **WHEN** `ot.has("host.plugins.install")` 返回 unsupported
- **THEN** 浏览与搜索正常，「获取」按钮禁用并提示需要升级宿主