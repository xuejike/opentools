# 官方插件：calc-pad（计算稿纸）

逐行计算的稿纸：每行写一个算式，右侧实时显示结果；支持变量、百分比、进制、单位换算。同时在主面板里直接输入算式就能看到结果（快速计算）。UI 设计稿见 `docs/UI.fig` 的“07 计算稿纸”页。

- 形态：**前台 wasm 插件**（非后台常驻），两个功能：快速计算（`list` 模式）、稿纸（`dsl` 模式）。
- 里程碑：快速计算 M2（作为第一个官方示例插件，用来验证 ABI 与 `list` 模式），稿纸 M3（依赖 `dsl` 模式、宿主原语 `text-area`，以及插件自带的组件 `<calc:sheet>`），汇率换算 M4 以后（需要联网，见 §11）。
- 灵感来自 Soulver、Numi 这类稿纸式计算器；不兼容它们的文件格式。

## 1. 目标与非目标

| 目标 | 说明 |
|---|---|
| 呼出即算 | 主面板输入 `(1280 + 15%) * 3` 立即显示结果，回车复制，无需打开任何窗口 |
| 稿纸 | 多行算式、变量、引用上一行、注释；每行结果实时刷新；多张稿纸，自动保存 |
| 精确 | 加减乘除使用十进制精确运算，`0.1 + 0.2` 就是 `0.3` |
| 可预测 | 无副作用、无循环、无用户函数；任何输入都在固定时间与内存内结束 |
| 低占用 | 内存 ≤ 16 MB，快速计算单次 ≤ 2 ms，稿纸 100 行刷新 ≤ 5 ms |
| 可测试 | 计算引擎是不依赖宿主的纯 Go 包，表驱动测试加模糊测试 |

非目标：绘图、符号运算（解方程、化简）、编程语言式的函数定义与流程控制、导入导出 Excel、首版的实时汇率。

## 2. 使用方式

| 入口 | 触发 | 行为 |
|---|---|---|
| 快速计算 | 主面板输入像算式的文本，如 `12*(3+4.5)`、`100+10%` | 结果项排在最前，显示 `= 90`；`Enter` 复制结果，`Tab` 打开“操作菜单”：复制“算式 = 结果”、在稿纸中打开 |
| 稿纸 | 关键字 `calc`、`jisuan`、`计算`、`稿纸`（拼音首字母 `jszz` 同样可匹配） | 打开稿纸窗口，恢复上次使用的稿纸 |
| 选中文本计算（可选） | 在超级面板里对选中的文本触发“计算” | 把选中的文本逐行送进稿纸计算，只显示不修改 |

稿纸快捷键：`Enter` 换行；`Ctrl+Enter` 复制当前行结果；`Ctrl+Shift+C` 复制全部结果；`Ctrl+N` 新建稿纸；`Ctrl+P` 切换稿纸；`Esc` 返回面板。

## 3. 表达式语言

### 3.1 一行的类型

| 形式 | 例子 | 说明 |
|---|---|---|
| 表达式 | `12 * (3 + 4.5)` | 显示结果 |
| 赋值 | `地板 = 86 * 45` | 定义变量，显示右值 |
| 注释 / 标题 | `# 装修预算`、`// 备注` | 不计算；行内 `# …` 之后为注释 |
| 空行 | | 不显示 |
| 带说明的表达式 | `总价: 3 * 25` | 冒号前为标签，只展示不参与计算 |

### 3.2 运算符与优先级（由高到低）

| 优先级 | 运算符 | 说明 |
|---|---|---|
| 1 | `()` 函数调用 | |
| 2 | `!`（后缀阶乘）、`%`（后缀百分号） | `5!`、`20%` |
| 3 | `^`（右结合）、`**` | `2^3^2 = 2^(3^2)` |
| 4 | 一元 `+` `-` | `-2^2 = -4` |
| 5 | `*` `/` `//`（整除）`mod`（取余，同 `%` 的二元用法见下） | 相邻的数与括号、变量可省略 `*`：`2(3+4)`、`3pi` |
| 6 | `+` `-` | |
| 7 | `in` / `to` / `as` | 单位与进制转换：`5 km in mile`、`255 in hex` |
| 8 | `=` | 赋值，仅在行首的 `名字 =` |

`%` 作为后缀是百分号，作为二元运算符写成 `mod`，避免歧义：`10 mod 3 = 1`。

### 3.3 百分比语义

| 写法 | 含义 | 例 |
|---|---|---|
| `20%` | `0.2` | |
| `a + b%` | `a × (1 + b/100)` | `1280 + 15% = 1472` |
| `a - b%` | `a × (1 - b/100)` | `200 - 10% = 180` |
| `a * b%` | `a × b/100` | `50 * 20% = 10` |
| `b% of a` | `a × b/100` | `20% of 50 = 10` |
| `a / b%` | `a / (b/100)` | `10 / 50% = 20` |
| `a as % of b` | `a / b` 以百分数显示 | `15 as % of 60 = 25%` |

### 3.4 变量与引用

- 变量名：字母（含中文）、数字、下划线，不以数字开头；不区分大小写；不能与内置函数、常量、单位同名（冲突时给出明确错误）。
- 变量在**同一稿纸内**自上而下定义；使用在定义之前报错“未定义”；重复赋值覆盖后者，之前的行不受影响。
- 内置引用：`prev`（上一个有结果的行）、`sum`（上方连续数值行之和，遇到空行或标题行重置）、`avg`（同理平均值）、`ans` 同 `prev`。

### 3.5 数字

| 形式 | 例 |
|---|---|
| 十进制 | `1234.5`、`1,234.5`（千分位逗号在输入时被忽略）、`.5` |
| 科学计数 | `1.5e3`、`2E-4` |
| 进制 | `0xFF`、`0b1010`、`0o17`；输出用 `in hex`、`in bin`、`in oct`、`in dec` |
| 常量 | `pi`、`e`、`tau`；`π` 也可 |
| 大小写后缀 | `1k`、`2.5M`、`3b`（千/百万/十亿，大小写均可，`b` 为十亿）；与单位冲突时以单位为准 |

### 3.6 函数

| 类别 | 函数 |
|---|---|
| 基础 | `abs` `round(x, n?)` `floor` `ceil` `trunc` `sign` `min(a, b, …)` `max(a, b, …)` `sum(a, b, …)` `avg(a, b, …)` `mod(a,b)` `gcd(a,b)` `lcm(a,b)` |
| 幂与对数 | `sqrt` `cbrt` `pow(a,b)` `exp` `ln` `log`（以 10 为底）`log2` `log(x, base)` |
| 三角 | `sin` `cos` `tan` `asin` `acos` `atan` `atan2(y,x)` `sinh` `cosh` `tanh`；参数单位由设置“角度单位”决定（弧度/角度），也可写 `sin(30 deg)` |
| 组合 | `fact(n)` `comb(n,k)` `perm(n,k)` |

不支持用户自定义函数、循环、条件语句。

### 3.7 单位换算

首版内置**静态单位**，不联网：

| 类别 | 单位（别名） |
|---|---|
| 长度 | `mm` `cm` `m` `km` `in` `ft` `yd` `mile`（`mi`）`里` `尺` `寸` |
| 质量 | `mg` `g` `kg` `t` `oz` `lb` `斤` `两` |
| 体积 | `ml` `l` `m3` `gal`（美制）`cup` |
| 面积 | `cm2` `m2` `km2` `ha` `亩` `sqft` `acre` |
| 温度 | `C` `F` `K`（仿射换算，不能做乘除，只能 `in` 转换） |
| 时间 | `ms` `s` `min` `h` `day` `week` `month`（30 天）`year`（365 天） |
| 数据 | `B` `KB` `MB` `GB` `TB`（1000 进制）、`KiB` `MiB` `GiB` `TiB`（1024 进制）、`bit` `Mbps` |
| 速度 | `m/s` `km/h` `mph` |

规则：量纲相同才能加减比较；`5 km + 300 m = 5.3 km`（结果取第一个操作数的单位）；`5 km in mile`；乘除产生复合单位时，只支持 `速度 = 长度 / 时间`、`面积 = 长度 × 长度` 两种常见组合，其他复合单位返回“不支持的组合”。单位表放在数据文件中，便于后续扩充。

### 3.8 错误

每行独立报错，不影响其他行；错误带列位置，界面在该行下划线并显示简短说明：

| 错误 | 示例 | 提示 |
|---|---|---|
| 语法错误 | `3 +` | 缺少操作数（第 3 列） |
| 未定义名称 | `abc + 1` | 未定义：abc |
| 除数为 0 | `10 / 0` | 除数为 0 |
| 定义域错误 | `sqrt(-1)`、`ln(0)` | sqrt 的参数不能为负 |
| 量纲不符 | `5 km + 3 kg` | 不能把 km 与 kg 相加 |
| 超出限制 | `99999!` | 阶乘上限 170 |

## 4. 数值精度

- `+ - * /`、百分比、整除、取余用 **精确有理数**（`math/big.Rat`）计算，`0.1 + 0.2 = 0.3`，`1/3*3 = 1`。
- 乘方：指数为整数（绝对值 ≤ 1000）时精确；否则用高精度浮点（`big.Float`，精度 128 位）。
- 开方、对数、三角、`exp` 等用 `big.Float` 或 `float64` 计算，结果带“约等于”标记 `≈`，不进入后续的精确推理（再参与运算时按浮点处理）。
- 显示：默认小数位“自动”（最多 10 位有效小数，去掉末尾 0）；可设 0–12 位固定小数；很大或很小的数自动用科学计数；千分位分隔符可开关。
- 复制到剪贴板的结果使用**不带千分位**的纯数字，避免粘贴到表格里出问题；“复制显示值”作为备选操作。

## 5. 架构

```
plugins/calc-pad/
├─ plugin.json
├─ main.go                  事件绑定：enter / search / action / change
├─ state.go                 状态契约（State / Actions），otp gen 的来源
├─ logic/                   纯逻辑，不依赖宿主，可原生测试
│  ├─ lexer.go              词法
│  ├─ parser.go             Pratt 解析器 → AST
│  ├─ eval.go               求值（环境：变量、上一行、单位）
│  ├─ number.go             有理数 / 浮点包装，格式化
│  ├─ units.go              单位表与换算
│  ├─ format.go             显示格式（千分位、科学计数、进制）
│  └─ sheet.go              多行稿纸：逐行求值、变量作用域、sum/avg
├─ ui/main.mgv              稿纸界面
├─ ui/mock.json             预览示例
├─ testdata/ tests/         表驱动用例、场景测试
```

- 目标语言：Go，发布用 TinyGo 构建以减小体积（`math/big` 在 TinyGo 下的可用范围需实测，见 §13；不可用时退回标准 Go 的 wasm，体积更大但功能一致）。
- 与 [12](../12-local-dev-workflow.md) 的流程一致：dev 时用 native 后端调试，场景测试在 native 与 wasm 两个后端各跑一遍。

## 6. 清单

快速计算走 `list` 模式，稿纸走 `dsl` 模式，所以 `ui` 声明在功能（feature）级别（见 [03](../03-plugin-model.md)）：

```json
{
  "id": "dev.opentools.calc-pad",
  "name": "计算稿纸",
  "version": "0.1.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "logo": "logo.png",
  "memoryMB": 16,
  "permissions": ["db", "clipboard.write", "window", "shortcut"],
  "features": [
    {
      "code": "quick",
      "explain": "快速计算",
      "ui": { "mode": "list" },
      "cmds": [
        { "type": "regex", "label": "计算", "match": "/^[0-9\\s.,()+\\-*/%^!eEpi]{3,}$/", "minLength": 3 }
      ]
    },
    {
      "code": "pad",
      "explain": "计算稿纸",
      "ui": { "mode": "dsl", "templates": ["ui/main.mgv"], "view": "main" },
      "cmds": ["calc", "jisuan", "计算", "稿纸"]
    }
  ],
  "sync": {
    "tables": { "sheet": { "key": "id", "strategy": "lww" } },
    "kv": true,
    "localOnlyPrefix": "local:"
  }
}
```

- 不申请 `net`、`fs`、`clipboard.read`、`clipboard.watch`；`shortcut` 用于可选的全局快捷键呼出稿纸（默认不注册，用户在插件设置里开启）。
- `quick` 的正则在宿主侧匹配，不加载 wasm；命中后才懒加载。正则故意**宽松**（只要像算式），由插件精确判断，不像算式时返回空结果，宿主不显示该项。像电话号码、日期（`2027-01-10`）这类也会命中正则，所以插件需要识别并返回空：规则见 §7.1。

## 7. 快速计算（list 模式）

### 7.1 流程

```
宿主：输入 "(1280 + 15%) * 3" 命中 regex → 懒加载（首次）→ ot_on_enter {code:"quick", payload:{text}}
插件：logic.EvalLine(text)
        成功 → results([{ id:"copy", title:"= 4,416", desc:"(1280 + 15%) * 3", actions:[...] }])
        失败 / 不像算式 → results([])    // 宿主不展示本插件的项
```

“不像算式”的判定（任一成立即返回空）：

| 规则 | 例 |
|---|---|
| 没有运算符和函数，只有一个数 | `12345` |
| 形如日期、时间、版本号、电话号码、IP | `2027-01-10`、`10:30`、`1.2.3`、`010-12345678` |
| 解析失败且未输完（以运算符结尾时仍显示上次结果，不报错） | `12 +` |

### 7.2 结果项

| 项 | 说明 |
|---|---|
| 主结果 | 标题 `= 4,416`；回车复制不带千分位的 `4416`；描述为规范化后的算式 |
| 操作 `copy-display` | 复制显示值 `4,416` |
| 操作 `copy-expr` | 复制 `(1280 + 15%) * 3 = 4416` |
| 操作 `open-pad` | 在稿纸中打开：新建一页稿纸，第一行为该算式，打开 `pad` 功能 |

`open-pad` 通过 `ot.window.show("main")` 与宿主的功能切换完成（若宿主不支持跨功能切换，退化为只复制并提示，实现时确认）。

## 8. 稿纸（dsl 模式）

### 8.1 状态契约（`state.go`）

```go
type Sheet struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Active bool   `json:"active"`
}

type State struct {
	Sheets     []Sheet  `json:"sheets"`
	Text       string   `json:"text"`       // 当前稿纸全文，v-model 绑定到 <calc:sheet>
	Results    []string `json:"results"`    // 与行一一对应的显示结果，空字符串表示该行无结果
	Errors     []string `json:"errors"`     // 与行对应的错误提示，空表示无错
	ErrCols    []int    `json:"errCols"`    // 错误起始列，-1 表示无
	Precision  int      `json:"precision"`  // -1 自动，0..12 固定小数位
	Angle      string   `json:"angle"`      // "rad" | "deg"
	Thousands  bool     `json:"thousands"`  // 千分位
	Status     string   `json:"status"`     // 底栏文字，如“已保存”“已复制 3,870”
}

type Actions interface {
	NewSheet()
	DeleteSheet(i int)
	SwitchSheet(i int)
	RenameSheet(i int, title string)
	CopyLine(i int)
	CopyAll()
	Clear()
}
```

`Text` 的变化通过 `change` 事件到达插件：插件把全文交给 `logic.Sheet.Eval` 逐行求值，再用一次 `state_set` 提交 `results`、`errors`、`errCols`。防抖由宿主做（输入停顿 80 ms 才投递 `change`，连续输入合并为一次），避免每个按键都进入 wasm。

### 8.2 界面（`ui/main.mgv`）

```html
<template name="main">
  <column fill>
    <row padding="8 12" gap="8" align="center">
      <select v-model="sheetIndex" :options="sheetTitles" />
      <button variant="ghost" @click="newSheet" :label="t('pad.new')"><icon src="./icons/plus.svg" /></button>
      <button variant="ghost" @click="copyAll">{{ t('pad.copyAll') }}</button>
      <spacer />
      <button variant="ghost" @click="clear">{{ t('pad.clear') }}</button>
    </row>
    <divider />
    <calc:sheet grow="1" v-model="text" :results="results" :errors="errors" :error-cols="errCols"
                :placeholder="t('pad.placeholder')" @copy-line="copyLine" />
    <divider />
    <row padding="6 12" gap="12" align="center">
      <text :color="theme.textMuted" font-size="12">{{ status }}</text>
      <spacer />
      <select v-model="precision" :options="precisionOptions" width="90" />
      <segmented v-model="angle" :options="angleOptions" />
      <switch v-model="thousands" :label="t('pad.thousands')" />
    </row>
  </column>
</template>
```

### 8.3 界面组件：插件自带，基于宿主原语

稿纸编辑器不再依赖宿主的专用组件，而是 calc-pad 自己的组件 `<calc:sheet>`（命名空间 `calc`，只在本插件内可见，见 [05](../05-plugin-ui.md#插件自定义组件)），用宿主原语搭成：

| 能力 | 用什么实现 |
|---|---|
| 多行等宽编辑、行号槽、不换行、横向滚动、500 行虚拟化 | 原语 `text-area`（`monospace`、固定行高、`wrap="off"`、`gutter`） |
| 错误行高亮与波浪下划线 | `text-area` 的 `decorations`，范围取自状态里的 `errors` / `errCols` |
| 语法着色（变量、函数、数字、注释） | `decorations`，由 calc-pad 的词法在插件内计算（行数不多，整稿一次算完） |
| 右侧结果列（右对齐，与每行对齐） | 同一固定行高的 `list` 或 `column`，`results[i]` 逐行显示；与 `text-area` 共用滚动位置（`@viewport` 同步） |
| 点击结果复制、`Ctrl+Enter` | `pointer-area` / 键盘事件 → `Emit("copyLine", i)` |

组件 ViewModel 约 100 行 Go，随插件打包；宿主不需要任何 calc 专用代码。依赖宿主提供的只有原语 `text-area`、`list`、`pointer-area` 和 `@viewport` 事件（见 [05](../05-plugin-ui.md#宿主原语内置组件)）。
## 9. 数据与同步

```sql
CREATE TABLE sheet (
  id        TEXT PRIMARY KEY,      -- ULID，ot.app.newId()
  title     TEXT NOT NULL,
  content   TEXT NOT NULL,         -- 稿纸全文
  position  INTEGER NOT NULL,      -- 顺序
  updated   INTEGER NOT NULL       -- 毫秒时间戳
);
CREATE TABLE kv (k TEXT PRIMARY KEY, v TEXT);
-- kv 键：precision、angle、thousands、lastSheet（local:lastSheet 不同步）
```

- 自动保存：`change` 后 500 ms 防抖写 `sheet`；切换稿纸、关闭面板（`ot_on_exit`）时立即写。
- 稿纸最多 50 张，每张 ≤ 64 KB、500 行；超出时在状态栏提示并拒绝新增。
- 同步：默认**不参与**；用户在“同步 → 插件数据”里开启后，`sheet` 表按 LWW 同步（整张稿纸为一行）。两台设备同时编辑同一张稿纸时后写入者胜，被覆盖的版本进冲突记录可还原（[13](../13-sync.md)）。
- 稿纸内容不属于敏感数据，但可能含金额，开启同步前仍显示加密同步的说明。

## 10. 资源与安全限制

| 项 | 限制 |
|---|---|
| 内存 | `memoryMB: 16` |
| 行数 / 行长 / 稿纸大小 | 500 行 / 1000 字符 / 64 KB |
| 解析嵌套深度 | 64 层，超出报“表达式过于复杂” |
| 数字规模 | 精确整数 ≤ 1000 位；指数 `|n| ≤ 1000`；阶乘 ≤ 170；`comb/perm` 结果 ≤ 1000 位 |
| 求值步数 | 每行 ≤ 10 000 个节点求值；每次 `change` 全稿总预算 ≤ 100 000 步，超出的行标记“已跳过” |
| 单位表 | 内置静态表，不接受稿纸里定义新单位 |
| 无副作用 | 求值不访问任何宿主 API，只有“复制”“保存”两个动作会调用 `ot.*` |

由于语言本身没有循环、递归、用户函数，求值必然终止；上述限制再给出内存与时间上界。宿主的 3 s 调用超时作为最后一层保护。

## 11. 汇率与联网（后续）

汇率换算（`100 usd in cny`）需要联网，放 M4 以后：

- 清单新增 `net:<汇率服务域名>`，安装时单独提示；插件每天最多拉取一次并把汇率表缓存到 `ot.db`，离线时使用缓存并标注日期。
- 数据源候选：公开的汇率 API（免费额度、协议、稳定性需核实）；也可由市场索引仓库定期提供一份静态汇率表，避免插件直接联网。**数据源未选定**，实现前评估。
- 没有汇率数据时，货币单位返回“需要汇率数据”，不影响其他功能。

## 12. 测试方案

| 层级 | 内容 |
|---|---|
| 单元（`go test ./logic/...`） | 表驱动用例（目标 ≥ 300 条）：优先级与结合性、百分比六种语义、精度（`0.1+0.2`、`1/3*3`）、变量作用域、`prev/sum/avg`、进制转换、单位换算（含温度仿射）、函数边界、各类错误及列位置 |
| 属性 / 模糊 | `go test -fuzz`：任意字节输入不 panic、不超时、不超内存；随机生成算式，对比精确运算与 `big.Rat` 参考实现 |
| 处理器（`ottest` 假宿主） | `Enter("quick", "12*3")` → 结果项；不像算式 → 空结果；`Change(text)` → `results/errors` 数组与行数一致；`Action("copyLine", 2)` → 调用 `clipboard.writeText("…")` 且参数为不带千分位的数字 |
| 场景（native + wasm 双后端） | 完整流程：打开稿纸、输入多行、新建/切换稿纸、关闭面板后再打开内容仍在；性能预算：100 行 `change` ≤ 5 ms，峰值内存 ≤ 16 MB |
| 界面 | 多套 `mock.json`：空稿纸、含错误行、500 行长稿纸、亮/暗主题、英文；截图快照对比 |

关键用例样例（写入测试数据）：

| 输入 | 期望 |
|---|---|
| `0.1 + 0.2` | `0.3` |
| `1280 + 15%` | `1,472` |
| `20% of 50` | `10` |
| `2^3^2` | `512` |
| `-2^2` | `-4` |
| `5 km in mile` | `3.107 mi` |
| `255 in hex` | `0xFF` |
| `sqrt(2) * pi` | `≈ 4.443` |
| `10 / 0` | 错误：除数为 0 |
| `5 km + 3 kg` | 错误：量纲不符 |
| `2027-01-10`（快速计算） | 空结果（识别为日期） |

## 13. 验收与待确认

验收：

- 快速计算：命中后（实例已缓存）输入到出结果 ≤ 50 ms；冷启动首次 ≤ 300 ms（含 wasm 实例化，目标值待实测）。
- 稿纸：100 行连续输入不卡顿；关闭重开内容保留；两种后端的场景测试结果一致。
- 精度与错误用例全部通过；模糊测试连续运行 10 分钟无崩溃。
- 权限：安装对话框只显示低、中风险项（`db`、`clipboard.write`、`window`、`shortcut`）。

待确认：

| 项 | 说明 |
|---|---|
| `math/big` 在 TinyGo 下的支持 | M2 开工前实测；不行则用标准 Go 构建或自写小型十进制库 |
| `text-area` 原语 | 需要与 mygo-dsl 对齐（`decorations`、`@viewport`、行号槽）；过渡方案：逐行 `text-input` + 右侧只读 `text`，行为完整但跨行选择体验较差 |
| `features[].ui` | 清单支持功能级 `ui`（[03](../03-plugin-model.md)），宿主需实现 |
| 快速计算的跨功能切换 | `open-pad` 能否在同一次交互里从 `quick` 切到 `pad` |
| 汇率数据源 | 见 §11，未选定 |
| 单位表范围与本地化 | 首版范围见 §3.7；中文单位（斤、亩、里）的别名与英文别名冲突时的优先级 |
