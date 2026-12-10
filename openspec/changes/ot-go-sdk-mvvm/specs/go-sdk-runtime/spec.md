## ADDED Requirements

### Requirement: ABI 封装
Go SDK SHALL 封装 `call`/`result` 的内存往返、`ot_alloc`/`ot_free`、异步 handle 到回调的映射与 JSON 编解码，使业务代码不接触指针。

#### Scenario: 业务代码不含内存操作
- **WHEN** 使用 SDK 编写 `list` 模式插件
- **THEN** 业务代码中没有 `unsafe`、`ot_alloc` 或手写 JSON 编码

#### Scenario: 异步回调
- **WHEN** 业务代码调用 `ot.Net.Fetch(req, cb)`
- **THEN** 收到 `done` 事件后 `cb` 被调用并带有解码后的响应

### Requirement: list 模式 ViewModel
SDK SHALL 允许用一个结构体实现 `OnSearch(query)`、`OnSelect(id)`、`OnEnter(payload)`，并自动把返回的结果项提交为 `results`。

#### Scenario: 搜索
- **WHEN** 宿主投递 `ot_on_search({query:"bj"})`
- **THEN** SDK 调用 `OnSearch("bj")` 并把返回项提交为 `results`

#### Scenario: 选择
- **WHEN** 宿主投递 `select` 动作，参数为 `["42"]`
- **THEN** SDK 调用 `OnSelect("42")`

### Requirement: Builder API
SDK SHALL 提供不依赖 ViewModel 的底层接口，直接注册事件处理器并提交 `results` 与 `state_set`。

#### Scenario: 直接注册
- **WHEN** 业务代码用 Builder API 注册 `OnEnter` 处理器
- **THEN** 不需要定义 ViewModel 结构体即可运行

### Requirement: TinyGo 兼容
SDK 与示例 SHALL 能用 TinyGo 构建为 wasm，且不依赖 goroutine 与 `reflect`。

#### Scenario: TinyGo 构建
- **WHEN** 对示例插件执行 TinyGo 构建
- **THEN** 构建成功并产出符合 ABI 的 wasm
