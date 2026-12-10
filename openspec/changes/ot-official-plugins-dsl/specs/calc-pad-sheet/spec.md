## ADDED Requirements

### Requirement: 稿纸界面
`pad` 功能 SHALL 以 `dsl` 模式打开稿纸：左侧 `text-area`（等宽、行号槽、错误行下划线），右侧结果列，每行结果实时刷新。

#### Scenario: 实时刷新
- **WHEN** 用户输入 `a = 3 * 25` 并换行输入 `a + 5`
- **THEN** 结果列分别显示 `75` 与 `80`

#### Scenario: 错误行
- **WHEN** 某行 `3 +`
- **THEN** 该行下划线并显示简短错误，其他行不受影响

### Requirement: 多张稿纸与自动保存
稿纸 SHALL 支持多张，`change` 后 500 ms 防抖写库，切换稿纸与 `ot_on_exit` 时立即写；每个用户最多 50 张，每张 ≤ 64 KB 且 ≤ 500 行。

#### Scenario: 超出上限
- **WHEN** 已有 50 张稿纸时新建
- **THEN** 状态栏提示并拒绝

#### Scenario: 关闭面板
- **WHEN** 用户在防抖期内关闭面板
- **THEN** 内容立即写入，重新打开后恢复

### Requirement: 快捷键
稿纸 SHALL 支持 `Ctrl+Enter` 复制当前行结果、`Ctrl+Shift+C` 复制全部结果、`Ctrl+N` 新建、`Ctrl+P` 切换、`Esc` 返回面板。

#### Scenario: 复制全部
- **WHEN** 按 `Ctrl+Shift+C`
- **THEN** 剪贴板含所有有结果的行
