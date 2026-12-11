## ADDED Requirements

### Requirement: 项目初始化
`otp init -t go --ui dsl <name>` SHALL 生成可构建的项目：`plugin.json`、源码、`ui/`、`otp.toml`、测试目录与 IDE 调试配置。

#### Scenario: 五分钟路径
- **WHEN** 新手依次执行 `otp init`、`otp dev`
- **THEN** 不超过 5 条命令即可在面板中看到插件响应

### Requirement: 校验
`otp check` SHALL 校验清单、模板与状态契约，并输出带文件、行、列的错误；`--wasm-compat` MUST 用 TinyGo 试编译并报告不兼容的包。

#### Scenario: 清单错误
- **WHEN** `plugin.json` 的 `id` 不合法
- **THEN** 输出 `plugin.json:3:9` 形式的错误并以非 0 退出

#### Scenario: TinyGo 不兼容
- **WHEN** 业务代码引用了 TinyGo 不支持的包
- **THEN** `--wasm-compat` 列出该包并失败

### Requirement: 构建与打包
`otp build` SHALL 调用 `otp.toml` 中的构建命令产出 wasm；`otp pack` MUST 生成合规 `.otp`，并把 `otp check` 作为前置步骤。

#### Scenario: 打包失败
- **WHEN** `otp check` 有错误
- **THEN** `otp pack` 失败且不产出 `.otp`

### Requirement: 模拟触发
`otp emit` SHALL 能触发 `enter`、`search`、`action`、`change`、`clipboard`、`shortcut`、`timer`、`window`、`locale`、`theme`，插件收到的事件 MUST 与真实触发一致。

#### Scenario: 模拟动作
- **WHEN** 执行 `otp emit action remove 0`
- **THEN** 插件收到 `{kind:"action",name:"remove",args:[0]}`
