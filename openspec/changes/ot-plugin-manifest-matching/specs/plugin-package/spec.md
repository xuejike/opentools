## ADDED Requirements

### Requirement: 包结构
宿主 SHALL 把 `.otp` 作为 zip 解析，必须包含 `plugin.json` 与 `main` 指向的 wasm；`ui/`、`assets/`、`logo.png`、`SIGNATURE` 为可选。

#### Scenario: 缺少入口
- **WHEN** 包内没有 `main` 指向的文件
- **THEN** 安装失败并报告缺失的文件名

#### Scenario: 路径穿越
- **WHEN** zip 条目名含 `..` 或绝对路径
- **THEN** 安装失败，不写入任何文件

### Requirement: 安装与卸载
安装 SHALL 解析清单、校验后把包放入插件目录，并只把指令表载入内存。卸载 MUST 删除包，并 MAY 按用户选择删除数据（SQLite 文件、授权记录）。

#### Scenario: 安装不加载 wasm
- **WHEN** 安装一个合法插件
- **THEN** 指令表可用于匹配，wasm 没有被实例化

#### Scenario: 卸载并保留数据
- **WHEN** 用户卸载插件并选择保留数据
- **THEN** 包被删除，插件数据目录与 SQLite 文件保留

### Requirement: 本地侧载标注
未签名的本地 `.otp` SHALL 被标注为“未验证”，安装前 MUST 要求用户显式确认。

#### Scenario: 侧载确认
- **WHEN** 用户安装未签名的本地包
- **THEN** 弹出确认并显示“未验证”，拒绝则不安装
