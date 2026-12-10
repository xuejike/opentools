## ADDED Requirements

### Requirement: ot.clipboard
`ot.clipboard` SHALL 提供 `readText`、`readHtml`、`readFiles`、`readImage`（异步，落盘返回路径句柄）、`writeText`、`writeFormats`；读需 `clipboard.read`，写需 `clipboard.write`。

#### Scenario: 无权限读取
- **WHEN** 插件未获 `clipboard.read` 却调用 `readText`
- **THEN** 返回 `permission_denied`

#### Scenario: 图片
- **WHEN** 插件调用 `readImage`
- **THEN** 宿主把图片写入文件并返回路径句柄，不把图像内容放进 wasm 内存

### Requirement: clipboard.change 事件
事件 SHALL 只带摘要：`seq`、`formats`、`text` 前 200 字符、`size`、`files`、`image`、`source`、`concealed`；宿主 MUST NOT 向插件投递 `concealed:true` 的内容，也 MUST NOT 向未获 `clipboard.watch` 的插件投递。

#### Scenario: 保密内容
- **WHEN** 密码管理器写入带保密标记的剪贴板
- **THEN** 插件不会收到该次 `clipboard.change`

#### Scenario: 摘要
- **WHEN** 复制一段 5000 字符的文本
- **THEN** 事件的 `text` 只含前 200 字符，`size` 为 5000

### Requirement: ot.shortcut
`ot.shortcut.register(name, accelerator)` SHALL 注册全局快捷键；冲突 MUST 返回 `invalid_argument`；触发时投递 `{kind:"shortcut",name}`。

#### Scenario: 冲突
- **WHEN** 注册的快捷键已被占用
- **THEN** 返回 `invalid_argument`

### Requirement: ot.timer
`ot.timer` SHALL 提供 `after`、`every`、`cancel`；最小间隔 1000 ms；`every` MUST 仅后台插件可用。

#### Scenario: 前台插件用 every
- **WHEN** 非后台插件调用 `every`
- **THEN** 返回 `permission_denied`

#### Scenario: 过短间隔
- **WHEN** 调用 `after("t", 100)`
- **THEN** 返回 `invalid_argument`

### Requirement: ot.text
`ot.text` SHALL 提供 `pinyin`（返回 `{full,initials}`）、`match`（模糊与拼音匹配并排序，返回索引与分数）、`formatDate`、`formatNumber`。

#### Scenario: 拼音
- **WHEN** 调用 `pinyin("你好")`
- **THEN** 返回 `{full:"nihao",initials:"nh"}`

#### Scenario: 匹配排序
- **WHEN** 对候选列表调用 `match("nh", [...])`
- **THEN** 返回按分数降序排列的索引与分数
