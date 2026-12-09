# 官方插件：json-tool（JSON 工具）

格式化、压缩、校验、转义、排序键、树视图、JSONPath 查询。在主面板里粘贴 JSON 就能一键格式化并复制，也可以打开独立的工具窗口处理大文件。UI 设计稿见 `docs/UI.fig` 的“08 JSON 工具”页。

- 形态：**前台 wasm 插件**，两个功能：快速处理（`list` 模式）、工具窗口（`dsl` 模式）。
- 里程碑：快速处理 M2（与 calc-pad 的快速计算一起，作为 `list` 模式的官方示例），工具窗口 M3（依赖宿主原语 `text-area`、`list`，以及插件自带的组件 `<json:editor>`、`<json:tree>`），JSONPath 过滤表达式、文件入口 M4。
- 隐私：JSON 里常含令牌、手机号等敏感数据，所以**默认不保存任何输入内容**（见 §9）。

## 1. 目标与非目标

| 目标 | 说明 |
|---|---|
| 零摩擦 | 复制一段 JSON，呼出面板粘贴或直接用关键字 `json` 即可处理，不用开网页 |
| 正确 | 严格遵循 RFC 8259；**数字原样保留**，`12345678901234567890`、`1.10`、`1e5` 不会被改写成浮点 |
| 友好的错误 | 指出行、列和原因，给出常见错误的修复建议（尾逗号、单引号、缺逗号） |
| 大文件 | 单次处理 ≤ 8 MB；格式化与压缩按词法流处理，不构建完整对象树；树视图懒加载 |
| 低占用 | 插件内存上限 64 MB；空闲不常驻；1 MB 格式化 ≤ 100 ms（目标值，待实测） |
| 可预测 | 键顺序默认保持原样；输出确定（同输入同选项，输出逐字节相同） |

非目标：JSON Schema 校验、JSON Patch / Merge Patch、在线请求接口（不联网）、编辑器级功能（多光标、代码折叠之外的重构）、与 YAML/XML/CSV 的互转（见 §12 的候选项，不承诺）。

## 2. 使用方式

| 入口 | 触发 | 行为 |
|---|---|---|
| 粘贴即处理 | 主面板输入以 `{` 或 `[` 开头的文本 | 结果项：格式化并复制、压缩并复制、在 JSON 工具中打开；无效时给出错误位置并提供“在工具中查看” |
| 选中文本处理 | 在超级面板里对选中的文本触发 | 同上，针对选中内容 |
| 工具窗口 | 关键字 `json`、`jsonfmt`、`格式化`（拼音首字母 `gsh` 同样可匹配） | 打开工具窗口；若剪贴板文本是 JSON，自动载入输入区（见 §9 的权限说明） |
| 文件（M4） | 在文件管理器选中 `.json` 文件后触发 | 在工具窗口打开，需用户授权对应目录（`fs:<scope>`） |

工具窗口快捷键：`Ctrl+Enter` 格式化；`Ctrl+Shift+M` 压缩；`Ctrl+Shift+V` 从剪贴板粘贴并格式化；`Ctrl+Shift+C` 复制输出；`Ctrl+F` 在树视图或输出中搜索；`Ctrl+1/2` 切换文本/树视图；`Esc` 返回。

## 3. 功能规格

### 3.1 格式化（美化）

| 选项 | 取值 | 默认 |
|---|---|---|
| 缩进 | 2 空格 / 4 空格 / Tab | 2 空格 |
| 紧凑短数组 | 只含标量且格式化后不超过 80 字符的数组保持单行 | 关 |
| 排序键 | 对所有对象的键按 Unicode 码点升序排序（稳定、递归；数组元素顺序不变） | 关（保持原顺序） |
| 非 ASCII 字符 | 保持原样 / 转为 `\uXXXX`（补充平面字符输出代理对） / 把 `\uXXXX` 还原为字符 | 保持原样 |
| 行尾换行 | 末尾加不加换行符 | 不加 |

- 空对象 `{}` 与空数组 `[]` 始终单行输出。
- 字符串内容按原样输出（保留原有转义写法），仅在“非 ASCII 字符”选项要求转换时才改写；不会擅自把 `\/` 改成 `/`。
- 数字按**原始文本**输出（不经过浮点），所以 `1.0`、`1E+2`、`-0` 保持不变。

### 3.2 压缩

去除所有无意义空白，其余按格式化的同一规则处理（数字原样、可选排序键与转义选项）。显示“原 61 B → 53 B”这样的体积变化。

### 3.3 校验

- 默认**严格模式**（RFC 8259）。可切换为**宽松模式**，接受：注释（`//`、`/* */`）、尾逗号、单引号字符串、无引号键、`+1`/`.5`/`5.` 形式的数字、`NaN/Infinity`（输出时转为 `null` 并提示）。宽松输入的输出始终是**标准 JSON**，并列出“已修复的 N 处”。
- 错误信息包含：行、列、字节偏移、期望的内容、出错位置前后的一行上下文和脱字符。
- 常见错误给修复建议，并提供“应用修复”一键处理：

| 错误 | 建议 |
|---|---|
| 数组/对象末尾多余逗号 | 删除该逗号 |
| 单引号字符串 | 改为双引号（并转义内部双引号） |
| 键没有引号 | 给键加双引号 |
| 两个值之间缺少逗号 | 在位置处插入逗号 |
| 注释 | 删除注释 |
| BOM（`\uFEFF`）开头 | 去掉 BOM |
| 字符串中有未转义的换行/控制字符 | 转义为 `\n` / `\uXXXX` |

- 其他提示（不阻止格式化）：对象里**重复的键**（保留全部，标出位置）、超过 2^53 的整数（提示在 JavaScript 中会丢失精度）、嵌套深度超过 1000 视为错误（“嵌套过深”）。
- 统计：是否有效、最大深度、对象数/数组数/键总数、输入与输出字节数。

### 3.4 转义与反转义

| 操作 | 说明 |
|---|---|
| 转义为字符串 | 把输入整体变成一个 JSON 字符串字面量（加引号并转义），便于嵌入代码或配置：`{"a":1}` → `"{\"a\":1}"` |
| 反转义 | 把一个 JSON 字符串字面量还原为其内容；若内容本身是 JSON，可继续格式化（常见于日志里被转义的 JSON） |
| 嵌套 JSON 字符串展开 | 树视图里，字符串值若是合法 JSON，提供“展开此字符串”操作 |

### 3.5 树视图

- 可折叠的树：键、值、类型徽标（`object {n}` / `array [n]` / 字符串 / 数字 / 布尔 / null）。
- 操作：展开/折叠全部、展开到第 N 层、在键或值中搜索（命中高亮并展开路径）、点击节点复制路径（`$.author.name`）、复制节点的值（子树按格式化 JSON）。
- **懒加载**：打开时只建立顶层索引（节点在输入文本中的偏移范围），展开某节点时才解析它的子节点；大文件不会一次性生成几十万个节点。同一时刻最多保留 20 万个节点，超出时提示并只读展开已有部分。

### 3.6 JSONPath 查询

首版实现子集（M3）：

| 语法 | 例 |
|---|---|
| 根 `$`、成员 `.key`、`['key']` | `$.author.name` |
| 数组下标、负下标、切片 | `$.tags[0]`、`$.tags[-1]`、`$.tags[0:2]` |
| 通配 `*`、递归下降 `..` | `$.author.*`、`$..name` |
| 多选 `[0,2]`、`['a','b']` | `$['id','name']` |

过滤表达式 `[?(@.price < 10)]` 放 M4；语法错误给出位置。结果列表显示匹配的路径与值，可单击跳转到树节点，可复制全部结果（作为 JSON 数组）。

## 4. 解析与格式化的实现要点

- **自写词法/解析器，不依赖 `encoding/json`**：TinyGo 对 `encoding/json` 与反射支持有限，且标准库会把数字转 `float64`、重排键，不满足“数字原样、键顺序保持”。
- **词法流（token stream）**：格式化与压缩直接对词法记号流输出，额外内存只有输出缓冲与一个深度栈，输入 8 MB 时峰值约为“输入 + 输出 + 少量栈”。
- **索引树（仅树视图与查询）**：为每个容器记录 `[起始偏移, 结束偏移, 子节点数, 类型]`，值在需要显示时才从原文切片并解码，避免复制字符串。
- **深度限制**：解析器使用显式栈（不用递归），最大深度 1000，超出返回“嵌套过深”，不会栈溢出。
- **确定性**：键排序使用稳定排序且按 UTF-8 字节序（等价于 Unicode 码点序）；输出换行统一为 `\n`。
- **容错修复**：宽松模式只改动错误位置，其他内容保持字节级不变，修复记录（位置、动作）一并返回，供界面逐条展示。

## 5. 架构

```
plugins/json-tool/
├─ plugin.json
├─ main.go                  事件绑定：enter / search / action / change
├─ state.go                 状态契约（State / Actions）
├─ logic/                   纯逻辑，不依赖宿主
│  ├─ lexer.go              词法（严格/宽松）
│  ├─ stream.go             记号流格式化、压缩、转义选项
│  ├─ index.go              索引树（懒加载）
│  ├─ validate.go           校验、错误位置、修复建议与应用
│  ├─ path.go               JSONPath 子集
│  ├─ sortkeys.go           键排序（基于索引）
│  └─ escape.go             字符串转义/反转义
├─ ui/main.mgv  ui/mock.json
├─ testdata/                黄金文件（输入/期望输出）
└─ tests/                   场景测试
```

语法着色与代码折叠由宿主的 `<code-editor language="json">` 完成，**不通过状态传递高亮片段**，避免大文本在 wasm 与宿主之间往返。

## 6. 清单

```json
{
  "id": "dev.opentools.json-tool",
  "name": "JSON 工具",
  "version": "0.1.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "logo": "logo.png",
  "memoryMB": 64,
  "permissions": ["db", "clipboard.read", "clipboard.write", "window"],
  "features": [
    {
      "code": "quick",
      "explain": "快速格式化",
      "ui": { "mode": "list" },
      "cmds": [
        { "type": "regex", "label": "格式化 JSON", "match": "/^\\s*[\\[{]/", "minLength": 2 }
      ]
    },
    {
      "code": "tool",
      "explain": "JSON 工具",
      "ui": { "mode": "dsl", "templates": ["ui/main.mgv"], "view": "main" },
      "cmds": ["json", "jsonfmt", "格式化"]
    }
  ],
  "sync": { "kv": true, "localOnlyPrefix": "local:" }
}
```

- `quick` 的正则只判断“以 `{` 或 `[` 开头”，命中后由插件完整解析；命中的文本既可能是 JSON 也可能是别的内容（如以 `[` 开头的普通文本），解析失败且错误出现在前几个字符时返回空结果，不打扰用户。
- 不申请 `net`、`fs`（M4 的文件入口再加 `fs:<scope>`）、`clipboard.watch`、`shortcut`。
- `clipboard.read` 只在两个时刻使用：用户通过关键字打开工具窗口时读取一次用于预填；用户点击“从剪贴板粘贴”时读取。不监听剪贴板，也不在后台读取。

## 7. 快速处理（list 模式）

```
宿主：输入 { "name": "openTools", ... } 命中 regex → ot_on_enter {code:"quick", payload:{text}}
插件：logic.Validate(text, lenient=true)
        有效   → results([格式化并复制, 压缩并复制, 在 JSON 工具中打开])
        无效   → results([“JSON 无效：第 L 行第 C 列 …”, 在 JSON 工具中查看])
        不像 JSON（错误出现在前 3 个字符内且无 { [ 结构）→ results([])
```

| 结果项 | 回车行为 |
|---|---|
| 格式化并复制（默认缩进 2，描述显示前 3 行预览与“✓ 有效 JSON · 3 个键 · 深度 2”） | 复制格式化后的文本，并隐藏面板 |
| 压缩并复制（描述：“61 B → 53 B”） | 复制压缩后的文本 |
| 在 JSON 工具中打开 | 打开工具窗口并预填输入 |
| 复制修复后的版本（仅无效且可自动修复时出现） | 复制应用修复后的格式化文本 |

主面板输入框能容纳的文本长度有限，大段 JSON 请用关键字 `json` 打开工具窗口（会从剪贴板预填）。

## 8. 工具窗口（dsl 模式）

### 8.1 状态契约

```go
type Fix struct {
	Line   int    `json:"line"`
	Col    int    `json:"col"`
	Action string `json:"action"` // "删除末尾逗号" 等，展示用
}

type TreeNode struct {
	ID       string `json:"id"`       // 稳定标识，等于其 JSONPath
	Path     string `json:"path"`
	Key      string `json:"key"`
	Kind     string `json:"kind"`     // object|array|string|number|bool|null
	Preview  string `json:"preview"`  // 值预览或 "{6}" "[3]"
	Depth    int    `json:"depth"`
	Expanded bool   `json:"expanded"`
	HasChild bool   `json:"hasChild"`
}

type State struct {
	Input       string     `json:"input"`        // v-model 绑定到输入编辑器
	Output      string     `json:"output"`       // 输出文本（文本视图）
	View        string     `json:"view"`         // "text" | "tree"
	Indent      string     `json:"indent"`       // "2" | "4" | "tab"
	SortKeys    bool       `json:"sortKeys"`
	CompactArr  bool       `json:"compactArr"`
	Unicode     string     `json:"unicode"`      // "keep" | "escape" | "unescape"
	Lenient     bool       `json:"lenient"`
	Valid       bool       `json:"valid"`
	ErrLine     int        `json:"errLine"`      // 0 表示无错误
	ErrCol      int        `json:"errCol"`
	ErrMsg      string     `json:"errMsg"`
	Fixes       []Fix      `json:"fixes"`
	Stats       string     `json:"stats"`        // "深度 2 · 8 个键 · 118 B → 171 B"
	Tree        []TreeNode `json:"tree"`         // 仅当前可见节点（已展开的扁平列表）
	Query       string     `json:"query"`        // JSONPath，v-model
	QueryResult []string   `json:"queryResult"`  // "$.author.name = \"xuejike\""
	QueryErr    string     `json:"queryErr"`
	Status      string     `json:"status"`
}

type Actions interface {
	Format()
	Minify()
	Validate()
	Escape()
	Unescape()
	PasteFromClipboard()
	CopyOutput()
	ApplyFixes()
	ToggleNode(id string)
	ExpandAll()
	CollapseAll()
	ExpandTo(level int)
	CopyPath(id string)
	CopyNode(id string)
	UnfoldString(id string)
	RunQuery()
}
```

- **树视图的数据**：状态里只放“当前可见”的扁平节点列表（已展开的节点及其子节点），用户展开某节点时由插件追加其子节点并 `state_set`。几十万节点的文档不会整体进入状态；列表由宿主 `ui.List` 虚拟化渲染。
- **输入变化**：宿主对 `v-model="input"` 防抖（输入停顿 150 ms）后投递 `change`；插件只做校验（流式扫描，不输出），更新 `valid`、`errLine/errCol/errMsg`、`stats`，**不在每次按键时重写输出**；点击“格式化”或开启“实时格式化”开关后才生成输出。

### 8.2 界面（`ui/main.mgv`）

```html
<template name="main">
  <column fill>
    <row padding="8 12" gap="8" align="center">
      <button variant="primary" @click="format">{{ t('json.format') }}</button>
      <button @click="minify">{{ t('json.minify') }}</button>
      <button @click="validate">{{ t('json.validate') }}</button>
      <toggle-button v-model="sortKeys">{{ t('json.sortKeys') }}</toggle-button>
      <menu-button :label="t('json.escape')" :items="escapeItems" />
      <divider vertical />
      <segmented v-model="indent" :options="indentOptions" />
      <spacer />
      <button variant="ghost" @click="pasteFromClipboard">{{ t('json.paste') }}</button>
      <button variant="ghost" @click="copyOutput">{{ t('json.copy') }}</button>
      <segmented v-model="view" :options="viewOptions" />
    </row>
    <divider />
    <split grow="1">
      <json:editor v-model="input" :error-line="errLine" :error-col="errCol" />
      <json:editor v-if="view == 'text'" :value="output" read-only />
      <column v-else>
        <row padding="6 10" gap="8"><text-input v-model="query" @submit="runQuery" :placeholder="'$.author.name'" /></row>
        <json:tree grow="1" source="tree" @toggle="toggleNode" @copy-path="copyPath" />
        <list-panel v-if="len(queryResult) > 0" source="queryResult" />
      </column>
    </split>
    <divider />
    <row padding="6 12" gap="10" align="center">
      <icon :src="valid ? './icons/ok.svg' : './icons/err.svg'" />
      <text font-size="12">{{ stats }}</text>
      <spacer />
      <button v-if="len(fixes) > 0" variant="outline" @click="applyFixes">{{ t('json.applyFixes') }}</button>
    </row>
  </column>
</template>
```

### 8.3 界面组件：插件自带，基于宿主原语

json-tool 的编辑器与树都是插件自己的组件（命名空间 `json`，只在本插件内可见，见 [05](../05-plugin-ui.md#插件自定义组件)）：

| 组件 | 实现 |
|---|---|
| `<json:editor>` | 原语 `text-area`（等宽、行号槽、虚拟化、只读开关）+ 着色：宿主上报 `@viewport(from, to)`，插件用 JSON 词法只对可见行（上下各预算 2 页）计算 `decorations` 回传；错误行/列用波浪下划线；括号匹配与折叠放 M4 |
| `<json:tree>` | 原语 `list`（虚拟化）+ 缩进行组件；数据是插件推送的**扁平可见节点列表**（见 §8.1 的 `TreeNode`），展开/折叠由动作 `ToggleNode` 追加或删除子节点；无递归组件 |
| 分栏、按钮组、分段控件 | 宿主原语 `split`、`button`、`segmented` |

要点与风险：

- 大文件着色依赖“上报可见范围 → 插件计算 → 回传”一次往返，首屏与快速滚动时可能先出现无着色文本再补上；应对与退路见 [05 的原语一节](../05-plugin-ui.md#宿主原语内置组件)。
- 编辑器与树的 ViewModel 代码随插件打包（约 300 行 Go），宿主不需要 JSON 专用代码。
- 若多个官方插件都要用同样的编辑器，可发布为组件库源码包（[05](../05-plugin-ui.md#组件复用组件库源码包m4)）按需复制，而不是让宿主内置。
## 9. 数据、隐私与权限

| 项 | 做法 |
|---|---|
| 输入与输出内容 | **默认不持久化**；关闭面板即丢弃（实例回收后内存也释放） |
| 最近记录（可选） | 设置里“保留最近 N 条（默认关闭，N≤20）”，只存**摘要**（前 80 字符 + 大小）与完整内容的本地副本；记录写入 `local:history`，**不同步**；可一键清空 |
| 设置 | 缩进、排序键、短数组、非 ASCII、宽松模式等写入 `kv`（可同步） |
| 剪贴板 | `clipboard.read` 仅在“关键字打开窗口时预填”和“点击粘贴”两处调用；插件不监听剪贴板（不申请 `clipboard.watch`） |
| 日志 | 不记录 JSON 内容；错误日志只记录位置与错误类型 |
| 权限提示 | 安装时显示：私有数据库、读取剪贴板（中风险）、写入剪贴板、窗口控制；没有网络与文件权限 |

## 10. 资源与限制

| 项 | 限制 |
|---|---|
| 单次输入大小 | 8 MB；超出提示并拒绝（建议拆分或用命令行工具） |
| 内存 | `memoryMB: 64`；格式化峰值约为输入 + 输出 + 栈 |
| 嵌套深度 | 1000 |
| 树视图节点 | 同时保留 ≤ 20 万个节点；单次展开子节点 ≤ 5000 个，超出分页（“显示更多”） |
| JSONPath 结果 | ≤ 10000 条，超出提示截断 |
| 单次调用时长 | 目标 ≤ 1 s；超过 3 s 宿主会终止实例。8 MB 输入的处理时间待实测，若不达标，改为分片处理（每次调用处理固定字节数，后续由定时事件继续，界面显示进度） |

## 11. 测试方案

| 层级 | 内容 |
|---|---|
| 单元（`go test ./logic/...`） | 词法、格式化、压缩、转义、排序键、校验、JSONPath 的表驱动用例（目标 ≥ 400 条）；黄金文件对比（`testdata/*.in.json` → `*.out.json`，覆盖各缩进、各选项组合） |
| 一致性套件 | 采用公开的 JSON 解析测试集（JSONTestSuite 的 `y_`/`n_`/`i_` 三类）：`y_` 必须通过，`n_` 严格模式必须报错，`i_`（实现自定）按本文规定处理并记录；**与 `encoding/json` 差分测试**（仅 native 测试中使用）：同一输入的“有效/无效”判断一致 |
| 数字保真 | 大整数、超精度小数、`-0`、`1E+2`、`1.0` 往返不变；与 `float64` 往返对比会丢失精度的用例必须保持原样 |
| Unicode | BOM、代理对、孤立代理项（按规定报错或原样保留）、`\u0000`、非 BMP 字符的转义与还原 |
| 模糊 | `go test -fuzz`：任意字节输入不 panic、不死循环、内存有界；深层嵌套（10 万层）被限制拦截 |
| 修复 | 每种可修复错误：修复后结果是有效 JSON，且除修复点外字节不变 |
| 处理器（`ottest`） | `Enter("quick", text)` 的三种结果；`Change(input)` 只更新校验字段不生成输出；`Action("format")` 输出与黄金文件一致；树节点展开/折叠状态补丁正确；权限被拒（`clipboard.read`）时“粘贴”给出友好提示 |
| 场景（native + wasm） | 打开→粘贴→格式化→切树视图→查询→复制；性能预算：1 MB 格式化 ≤ 100 ms、峰值内存 ≤ 64 MB、树视图首屏 ≤ 50 ms |
| 界面 | `mock.json` 多套状态：空、有效小文档、有错误、1 万节点树、长字符串、亮/暗主题；截图快照 |

## 12. 后续候选（不承诺）

| 项 | 说明 |
|---|---|
| JSON ↔ YAML / TOML、JSON → CSV | 需要解析器与格式化器，体积与范围较大 |
| JSON → Go struct / TypeScript interface | 常见开发需求，规则多（命名、可选字段） |
| JSON Schema 校验 | 范围大，需独立设计 |
| 文件入口与保存回文件 | 依赖 `fs:<scope>` 授权与对话框，放 M4 |
| 对比（diff）两段 JSON | 需要结构化对比组件 |

## 13. 验收与待确认

验收：

- 主面板粘贴 JSON 后 ≤ 50 ms 出结果（实例已缓存），冷启动首次 ≤ 300 ms（目标值，待实测）。
- 格式化后再压缩、再格式化，结果稳定（幂等）；数字、字符串转义、键顺序保持（未开启排序时）。
- 一致性套件 `y_` 全部通过，`n_` 严格模式全部报错。
- 8 MB 输入不崩溃、不超内存；树视图在 1 万节点时滚动流畅。
- 在 native 与 wasm 两个后端的场景测试结果一致。
- 安装对话框只显示低、中风险权限项。

待确认：

| 项 | 说明 |
|---|---|
| `text-area`、`split` 原语 | 需要与 mygo-dsl 对齐；着色往返的延迟需实测（[05](../05-plugin-ui.md#宿主原语内置组件)） |
| 大文件的处理时间 | 8 MB 在 wasm 下的格式化耗时需实测，决定是否需要分片 |
| 宽松模式的边界 | JSON5 的子集范围（`NaN`、十六进制数字等）是否全部支持 |
| 跨功能切换 | 快速处理里“在 JSON 工具中打开”与 calc-pad 的 `open-pad` 同一问题 |
| 错误信息的本地化 | 中英文错误文案与修复建议的维护方式 |
