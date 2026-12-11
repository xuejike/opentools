## ADDED Requirements

### Requirement: 结构化差异结果
系统 SHALL 输出机器可读的 JSON 差异结果，供 CI 判定。结果 MUST 包含每个匹配节点的布局差异（期望/实际几何与偏移量）、配色差异（期望 hex、实际 hex、ΔE、分级）、缺失/多余节点，以及整体判定（通过/警告/失败）。

#### Scenario: 生成 JSON 结果
- **WHEN** 一次验证运行结束
- **THEN** 产出 JSON，含节点级差异列表与整体 verdict 字段

#### Scenario: 整体判定聚合
- **WHEN** 任一节点存在"失败"级差异
- **THEN** 整体 verdict 为失败；仅有警告时为警告；全部通过时为通过

### Requirement: 人类可读报告
系统 SHALL 生成 Markdown 摘要（可贴 PR）与自包含 HTML 报告。HTML MUST 提供设计稿/实际/diff 三联动视图，布局差异以红框标注、配色差异以橙色填充并标注期望与实际色块。亮暗主题 MUST 各出一份。

#### Scenario: Markdown 摘要
- **WHEN** 验证完成
- **THEN** 输出含节点差异表格（节点名、布局差异、配色差异、判定）的 Markdown

#### Scenario: HTML 叠加图
- **WHEN** 打开 HTML 报告
- **THEN** 可并排查看设计/实际/diff，差异区域以框或填充高亮并附期望/实际值

### Requirement: 阈值门禁
系统 SHALL 依据可配置阈值决定进程退出码：存在失败级差异时退出码 MUST 非零，仅警告或全部通过时退出码为零。阈值（布局容差、ΔE 分级、像素差异率）MUST 可配置。

#### Scenario: 失败阻断
- **WHEN** 验证发现失败级差异
- **THEN** 进程以非零退出码结束，CI 判定为失败

#### Scenario: 仅警告放行
- **WHEN** 验证只产生警告级差异
- **THEN** 进程以零退出码结束，报告仍列出警告

### Requirement: CI 集成
系统 SHALL 提供可在 CI 运行的验证流程。静态检查 MUST 能 headless 运行；运行时截图验证 MUST 在具备交互式桌面的 runner（Windows）上执行，失败时 MUST 上传 HTML/JSON 报告为 artifact 以便诊断。

#### Scenario: 静态检查 headless
- **WHEN** 在无 GUI 的环境运行静态布局/配色检查
- **THEN** 检查正常完成并产出结果，不依赖窗口渲染

#### Scenario: 失败上传报告
- **WHEN** CI 中运行时验证失败
- **THEN** HTML 与 JSON 报告作为 artifact 上传，供下载查看