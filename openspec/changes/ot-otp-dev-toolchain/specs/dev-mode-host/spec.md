## ADDED Requirements

### Requirement: 开发者模式开关
宿主 SHALL 仅在“设置 → 开发者模式”开启后接受 dev 连接；连接通道 MUST 仅当前用户可访问。

#### Scenario: 未开启
- **WHEN** 开发者模式关闭时 `otp dev` 尝试附着
- **THEN** 连接被拒绝，终端提示如何开启

### Requirement: dev 插件待遇
dev 插件 SHALL 直接加载目录，带 DEV 徽标；清单声明的权限默认授予并弹出一次性提示；未声明的权限 MUST 拒绝并提示缺少的权限；数据 MUST 使用独立目录 `dev/<插件ID>/`。

#### Scenario: 未声明权限
- **WHEN** dev 插件调用 `net.fetch` 但未声明 `net:*`
- **THEN** 返回 `permission_denied`，日志写明“缺少权限，请在 plugin.json 声明”

#### Scenario: 数据隔离
- **WHEN** 同 ID 的插件已安装，dev 插件写入数据
- **THEN** 已安装版本的数据不受影响

### Requirement: 热重载
宿主 SHALL 按变更类型热重载：源码变更重新实例化 wasm 并重放最近一次 `enter`；`.mgv` 变更只更新预览；`plugin.json` 变更重新解析并收回被删除的权限；构建失败 MUST 保留上一次可用版本。

#### Scenario: 构建失败
- **WHEN** 源码有编译错误
- **THEN** 旧实例继续运行，终端与宿主错误条显示 `文件:行:列`

#### Scenario: 收回权限
- **WHEN** 从 `plugin.json` 删除了 `net:api.example.com`
- **THEN** 该权限立即失效

### Requirement: 独立实例
`otp dev --standalone` SHALL 启动独立 dev 宿主，使用独立数据目录与单实例锁，默认快捷键 `Alt+Shift+Space`。

#### Scenario: 与已安装宿主并存
- **WHEN** 已安装宿主正在运行，同时启动 `--standalone`
- **THEN** 两者互不影响
