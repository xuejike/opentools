## Why
M2 需要两个真实插件来验证 ABI、SDK 与工具链：`calc-pad` 的快速计算与 `json-tool` 的快速处理，二者都是 `list` 模式。计算引擎与 JSON 引擎是不依赖宿主的纯 Go 包，M3 的稿纸与工具窗口复用它们。

## What Changes
- `plugins/calc-pad`：表达式引擎（十进制精确运算、百分比语义、变量与 `prev/sum/avg`、函数、静态单位换算、逐行错误），快速计算功能（`regex` 命中，“不像算式”判定，复制操作）。
- `plugins/json-tool`：JSON 引擎（严格与宽松解析、格式化、压缩、校验与错误位置、自动修复、转义与反转义），快速处理功能（格式化并复制、压缩并复制、错误提示）。
- 两个插件都用 Go SDK 的 `list` 模式 ViewModel，TinyGo 构建，并作为场景测试的参照插件。
- 验证并记录 `math/big` 在 TinyGo 下的支持。

不在本变更：稿纸与工具窗口的 `dsl` 界面、JSONPath 与树视图（见 `ot-official-plugins-dsl`）。

## Capabilities
### New Capabilities
- `calc-engine`: 表达式语言、精度、百分比、函数、单位、错误。
- `calc-quick-feature`: 快速计算的命中、结果项与操作。
- `json-engine`: 解析、格式化、压缩、校验、修复、转义。
- `json-quick-feature`: 快速处理的命中、结果项与操作。

### Modified Capabilities
<!-- 无 -->

## Impact
- 新增 `plugins/calc-pad`、`plugins/json-tool`（含 `logic/` 纯 Go 包与测试）。
- 依赖 `ot-wasm-runtime-abi`、`ot-go-sdk-mvvm`、`ot-otp-dev-toolchain`。
- 资源目标：calc-pad 内存 ≤ 16 MB，快速计算单次 ≤ 2 ms；json-tool 单次输入 ≤ 8 MB。
