## ADDED Requirements
### Requirement: 加载消息目录
`Load` SHALL 支持 `WithLocales(dir, source)`，从 `fsys` 的 `dir` 子目录读取 `<BCP 47 规范标记>.json` 消息目录（ARB 格式、ICU MessageFormat），`source` 为源语言，默认 `en`。目录 MUST 属于该次 `Load` 返回的 `Document`，MUST NOT 注册到 mygo 的全局目录。宿主 MAY 用 `WithCatalog(*i18n.Catalog)` 传入自己的目录。

#### Scenario: 从 zip 包加载
- **WHEN** `fsys` 是 `zip.Reader`，包内有 `locales/en.json` 与 `locales/zh-Hans.json`，调用 `WithLocales("locales", "en")`
- **THEN** 目录加载成功，`t()` 可用

#### Scenario: 目录不存在
- **WHEN** `fsys` 中没有该子目录
- **THEN** 不启用目录，`t()` 按 `Host.Translate` 或显示键处理，不报错

#### Scenario: 两个文档互不影响
- **WHEN** 两个 `Document` 各自 `WithLocales`，键相同、文本不同
- **THEN** 各自渲染自己的文本，应用的全局语言集合不变

### Requirement: t 函数
`t('key', 参数…)` SHALL 取当前语言的消息并格式化。位置参数 MUST 按先 `@键.placeholders` 顺序、再消息中首次出现顺序对应占位符。语言 SHALL 取自 `ui.Context.Locale()`，语言变化后下一帧自动更新。

#### Scenario: 复数
- **WHEN** 消息为 `{count, plural, =0 {No files} one {# file} other {# files}}`，模板 `{{ t('filesSelected', n) }}` 且 `n` 为 3
- **THEN** 显示 `3 files`

#### Scenario: 语言切换
- **WHEN** 应用语言从 `en` 变为 `zh-Hans`
- **THEN** 下一帧所有 `t()` 文本显示中文

#### Scenario: 无参数缓存
- **WHEN** 同一无参数消息在连续多帧显示
- **THEN** 只格式化一次，之后只查缓存

#### Scenario: 日期参数
- **WHEN** 占位符 `type` 为 `DateTime`，传入 RFC 3339 字符串
- **THEN** 按语言的区域惯例写出日期

### Requirement: 回退与缺失
消息查找 SHALL 先取与请求语言最匹配的语言（`zh-TW` 用 `zh-Hant`），再沿 CLDR 父级，再到源语言；键仍不存在时 SHALL 显示键本身，并只记录一次。

#### Scenario: 翻译缺失
- **WHEN** `de.json` 缺少键 `greeting`，应用语言为 `de`
- **THEN** 显示源语言的 `greeting`

#### Scenario: 键不存在
- **WHEN** 所有语言都没有键 `x`
- **THEN** 显示 `x`，日志只记录一次

### Requirement: 与 Host.Translate 的关系
`Host.Translate(fn)` SHALL 保留。同时配置消息目录时，目录优先，目录里没有的键再回退到 `fn`。

#### Scenario: 回退到宿主翻译
- **WHEN** 目录中没有键 `legacy.title`，且设置了 `Host.Translate`
- **THEN** 使用 `fn` 的返回值

### Requirement: 模板内组件的翻译
模板内组件里的 `t` SHALL 在使用该组件的文档的消息目录里查找键。

#### Scenario: 组件内文本
- **WHEN** 组件模板含 `{{ t('todo.remove') }}`
- **THEN** 使用所在文档目录里的该键

### Requirement: 消息目录检查
`mygo-dsl check` 与 `dsl.Check` SHALL 在提供目录时检查：错误——文件名不是规范标记或 `@@locale` 不符、消息无法解析、翻译有而源语言没有的键或参数、占位符按类型不允许的方式使用、两键映射到同一函数名；警告——翻译缺少的消息、翻译省略的参数、缺少或多余的复数分支、未使用的占位符。

#### Scenario: 多余的键
- **WHEN** `de.json` 含源语言没有的键 `extra`
- **THEN** 报错，指出文件与键

#### Scenario: 缺少翻译
- **WHEN** `de.json` 缺少键 `greeting`
- **THEN** 给出警告，不阻止

#### Scenario: 无法解析的消息
- **WHEN** 某消息的 `{count, plural, …` 括号不匹配
- **THEN** 报错并给出消息位置

### Requirement: 模板中键与参数检查
检查 SHALL 要求模板中字面量键存在于源语言目录，参数个数与该消息的占位符个数一致；字面量参数类型与占位符 `type` 不符给出警告；键拼写相近时给提示；键为非字面量时只给“无法检查”警告。

#### Scenario: 拼写错误
- **WHEN** 模板写 `t('filesSelcted', n)`，源语言有 `filesSelected`
- **THEN** 报错“未知键 filesSelcted，你是否想写 filesSelected”，带行列

#### Scenario: 参数个数不符
- **WHEN** 消息有一个占位符，模板传了两个参数
- **THEN** 报错，指出期望与实际个数

#### Scenario: 动态键
- **WHEN** 模板写 `t(key)`
- **THEN** 给出警告，说明无法静态检查

### Requirement: 预览语言
预览 SHALL 支持 `--locales <dir>`、`--lang <tag>`，并以 `Ctrl+L` 在目录语言与伪区域设置 `en-XA`、`ar-XB` 间循环。伪区域设置 MUST 只作用于预览所选语言，不修改系统或应用的已保存语言。

#### Scenario: 伪区域设置
- **WHEN** 切到 `en-XA`
- **THEN** 源语言消息中的字母带重音、变长约三分之一并加方括号，模板里的静态文字保持不变

#### Scenario: 从右到左
- **WHEN** 切到 `ar-XB`
- **THEN** 预览按从右到左布局，未镜像的内容因此暴露
