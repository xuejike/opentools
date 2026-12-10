## ADDED Requirements

### Requirement: 编辑器与着色
`<json:editor>` SHALL 基于 `text-area`，根据 `viewport` 事件只对可见范围上下各预算 2 页计算着色，并通过 `decorations` 回传。

#### Scenario: 大文件滚动
- **WHEN** 打开 8 MB 的 JSON 并滚动
- **THEN** 只计算可见范围附近的着色，界面不卡顿

### Requirement: 树视图
`<json:tree>` SHALL 用虚拟化列表加缩进行实现，打开时只建立顶层索引，展开时才解析子节点；同一时刻节点数 ≤ 20 万，单次展开 ≤ 5000 个并分页。

#### Scenario: 展开
- **WHEN** 展开含 1 万个子项的数组
- **THEN** 先显示前 5000 个并提供“显示更多”

#### Scenario: 复制路径
- **WHEN** 点击节点复制路径
- **THEN** 剪贴板内容为 `$.author.name` 这样的路径

### Requirement: JSONPath 子集
查询 SHALL 支持根、成员、下标、负下标、切片、通配、递归下降、多选；语法错误 MUST 指出位置；结果 ≤ 10000 条，超出提示截断。

#### Scenario: 递归下降
- **WHEN** 查询 `$..name`
- **THEN** 列出所有层级中的 `name` 路径与值

#### Scenario: 语法错误
- **WHEN** 查询 `$.[`
- **THEN** 提示错误位置

### Requirement: 校验与一键修复
工具窗口 SHALL 显示校验错误的行、列与上下文，并对可修复错误提供“应用修复”。

#### Scenario: 尾逗号
- **WHEN** 输入含尾逗号
- **THEN** 提示建议“删除该逗号”，点击后文本被修复

### Requirement: 输入限制
单次输入 SHALL ≤ 8 MB，超出时提示并拒绝。

#### Scenario: 超限
- **WHEN** 粘贴 10 MB 文本
- **THEN** 提示并拒绝处理
