## ADDED Requirements

### Requirement: 设计规格导出
系统 SHALL 提供可重复执行的导出脚本，从 OpenPencil 设计稿（`docs/UI.op`）合并 `op layout`（解析后几何）与 `op get`（颜色、字体、自动布局规则）的输出，按节点 id 关联，生成机器可读的 `design-spec.json`。导出 MUST 不依赖运行中的 OpenPencil 实例（仅使用 `--file` 模式）。

#### Scenario: 成功导出完整规格
- **WHEN** 对包含多画板的 `.op` 文件执行导出脚本
- **THEN** 每个画板生成一个规格条目，其节点包含 id、名称、类型、相对几何（x/y/width/height）、填充色（hex）、字体属性（text 节点）与自动布局规则（layout/gap/padding/对齐，如存在）

#### Scenario: 弹性尺寸已解析
- **WHEN** 设计节点的宽度为 `fill_container` 等弹性值
- **THEN** 规格中的 width/height 为 `op layout` 解析后的实际数值，不保留弹性表达式

#### Scenario: 无运行实例也可导出
- **WHEN** 本机没有启动 OpenPencil 应用
- **THEN** 导出脚本仍成功完成，不报"需要运行实例"类错误

### Requirement: 规格归一化
导出的规格 SHALL 以画板为独立单元：节点坐标 MUST 转换为相对画板原点的坐标；颜色 MUST 归一化为 `#rrggbb` 形式；画板 MUST 按名称识别主题（亮色/暗色）与所属界面，供验证侧按界面+主题选取。

#### Scenario: 绝对坐标转相对坐标
- **WHEN** `op layout` 输出画布绝对坐标（如画板原点 x=2780）
- **THEN** 规格中所有节点坐标减去所属画板原点，画板自身原点为 (0,0)

#### Scenario: 主题识别
- **WHEN** 画板名称包含"亮色"或"暗色"（或 light/dark）
- **THEN** 对应规格条目的 theme 字段分别为 `light` / `dark`

### Requirement: 导出确定性
对同一份未变更的 `.op` 文件，重复导出 SHALL 产生内容一致的 `design-spec.json`（节点顺序稳定），使规格文件可提交入库并在 CI 中直接消费。

#### Scenario: 重复导出结果一致
- **WHEN** 设计稿未变更且连续执行两次导出
- **THEN** 两次输出文件内容完全一致