## ADDED Requirements

### Requirement: 指令类型
匹配器 SHALL 支持 `keyword`、`regex`、`over`、`files`、`img`、`window`。每种类型 MUST 生成文档规定形态的 `payload`：`keyword` 无，`regex` 与 `over` 为 `{text}`，`files` 为 `[{path,name,isDir}]`，`img` 为 `{path}`，`window` 为 `{app,title,pid}`。

#### Scenario: 关键字前缀与拼音
- **WHEN** 指令为 `keyword: "天气"`，输入 `tq`
- **THEN** 该指令命中

#### Scenario: 正则
- **WHEN** 指令为 `regex ^\d+$`，输入 `123`
- **THEN** 命中，`payload` 为 `{text:"123"}`

#### Scenario: 文件扩展名
- **WHEN** 指令为 `files` 且 `extensions` 为 `png`，用户选中了 `a.png`
- **THEN** 命中，`payload` 包含该文件

### Requirement: 正则安全
正则 SHALL 使用 Go RE2 语法，在安装时编译；编译失败 MUST 使安装失败。

#### Scenario: 非法正则
- **WHEN** `match` 为 `(?<=a)b`
- **THEN** 安装失败并指出该指令位置

### Requirement: 匹配不加载 wasm
匹配过程 MUST NOT 实例化任何插件。

#### Scenario: 未命中的插件
- **WHEN** 输入未命中某插件的任何指令
- **THEN** 该插件的 wasm 保持未加载

### Requirement: 排序
同一输入命中多个指令时，结果 SHALL 按 匹配精度 > 使用频次 > 安装时间 排序；`over` 类型 MUST 排在其他类型之后。

#### Scenario: over 靠后
- **WHEN** 一个 `keyword` 与一个 `over` 同时命中
- **THEN** `keyword` 在前

#### Scenario: 频次决定
- **WHEN** 两个 `keyword` 精度相同，其中一个使用次数更多
- **THEN** 使用次数多的在前
