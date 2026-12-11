## ADDED Requirements

### Requirement: 精确十进制
加减乘除 SHALL 使用十进制精确运算。

#### Scenario: 浮点陷阱
- **WHEN** 计算 `0.1 + 0.2`
- **THEN** 结果为 `0.3`

### Requirement: 百分比语义
引擎 SHALL 按文档规则解释百分比：`a + b%` = `a×(1+b/100)`，`a - b%` = `a×(1-b/100)`，`a * b%` = `a×b/100`，`b% of a` = `a×b/100`，`a / b%` = `a/(b/100)`，`a as % of b` = `a/b` 以百分数显示。

#### Scenario: 加百分比
- **WHEN** 计算 `1280 + 15%`
- **THEN** 结果为 `1472`

#### Scenario: of
- **WHEN** 计算 `20% of 50`
- **THEN** 结果为 `10`

### Requirement: 运算符优先级
引擎 SHALL 按文档优先级求值：`^` 右结合，一元负号低于 `^`，相邻数与括号可省略 `*`。

#### Scenario: 右结合与负号
- **WHEN** 计算 `2^3^2` 与 `-2^2`
- **THEN** 结果分别为 `512` 与 `-4`

#### Scenario: 省略乘号
- **WHEN** 计算 `2(3+4)`
- **THEN** 结果为 `14`

### Requirement: 变量与引用
引擎 SHALL 支持自上而下的变量赋值、`prev`、`ans`、`sum`、`avg`；使用未定义变量 MUST 报错。

#### Scenario: 引用上一行
- **WHEN** 第一行 `3 * 25`，第二行 `prev + 5`
- **THEN** 第二行结果为 `80`

#### Scenario: 未定义
- **WHEN** 计算 `abc + 1`
- **THEN** 该行报错“未定义：abc”

### Requirement: 单位换算
引擎 SHALL 支持文档列出的静态单位；量纲不同的加减 MUST 报错；温度只能用 `in` 转换。

#### Scenario: 长度换算
- **WHEN** 计算 `5 km + 300 m`
- **THEN** 结果为 `5.3 km`

#### Scenario: 量纲不符
- **WHEN** 计算 `5 km + 3 kg`
- **THEN** 报错“不能把 km 与 kg 相加”

### Requirement: 逐行错误与限制
每行 SHALL 独立报错并带列位置；引擎 MUST 有固定上限（如阶乘上限 170），任何输入都在固定时间与内存内结束。

#### Scenario: 除数为 0
- **WHEN** 计算 `10 / 0`
- **THEN** 该行报“除数为 0”，不影响其他行

#### Scenario: 阶乘上限
- **WHEN** 计算 `99999!`
- **THEN** 报“阶乘上限 170”
