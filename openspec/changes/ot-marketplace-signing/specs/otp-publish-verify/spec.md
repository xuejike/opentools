## ADDED Requirements

### Requirement: otp publish
`otp publish` SHALL 为新版本生成只新增 `versions/<ver>.json` 的 PR，内容含 `version`、`apiVersion`、`minHostVersion`、`url`、`sha256`、`signature`、`size`、`permissions`、`notes`、`date`。

#### Scenario: 生成 PR
- **WHEN** 对已签名的包执行 `otp publish`
- **THEN** 生成的 PR 只含一个新的 `versions/*.json`

### Requirement: otp install
`otp install ./x.otp` SHALL 侧载到真实宿主，走与市场安装相同的校验与权限确认流程。

#### Scenario: 权限确认
- **WHEN** 侧载声明了 `clipboard.watch` 的包
- **THEN** 显示权限确认并高亮高风险项

### Requirement: otp verify
`otp verify` SHALL 在临时环境中依次执行干净安装、升级、压力测试，强制使用 wasm 后端，并产出报告；MUST 能在无图形环境的 CI 中完整运行。

#### Scenario: CI 运行
- **WHEN** 在无显示的 CI 中运行 `otp verify`
- **THEN** 报告产出，失败步骤使退出码非 0
