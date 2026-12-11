## ADDED Requirements

### Requirement: 导出与返回值
宿主 SHALL 在实例化后调用 `_initialize`（如导出），再调用 `ot_on_*`。返回 `0` 表示成功，非 0 由宿主记录日志，不影响实例存活。

#### Scenario: 非 0 返回
- **WHEN** `ot_on_enter` 返回 `7`
- **THEN** 宿主记录错误码，实例保持可用

### Requirement: 内存约定
字符串与 JSON SHALL 为 UTF-8，以 `(ptr,len)` 传递。宿主向插件传数据 MUST 先调用 `ot_alloc`，`ot_on_*` 返回后由宿主调用 `ot_free`。

#### Scenario: 宿主写入
- **WHEN** 宿主要投递事件
- **THEN** 先 `ot_alloc(len)`，写入 JSON，调用 `ot_on_event(ptr,len)`，返回后 `ot_free(ptr)`

### Requirement: 结果取回
`result(handle, buf, cap)` SHALL 返回实际字节数；`n > cap` 表示缓冲不足，插件按 `n` 重新分配再调用；`n < 0` 表示 handle 无效。

#### Scenario: 缓冲不足
- **WHEN** 结果 5000 字节，`cap` 为 1024
- **THEN** 返回 5000，插件重新分配后再次调用得到完整数据

### Requirement: 统一错误格式
`result` 取回的 JSON SHALL 为 `{ok:true,data}` 或 `{ok:false,error:{code,message}}`，`code` 取自 `permission_denied`、`invalid_argument`、`not_found`、`timeout`、`limit_exceeded`、`unsupported`、`internal`。

#### Scenario: 未知方法
- **WHEN** 插件调用不存在的 `foo.bar`
- **THEN** 返回 `{ok:false,error:{code:"unsupported"}}`

### Requirement: 同步与异步调用
同步方法 SHALL 立即得到结果；异步方法 SHALL 立即返回 handle，完成后宿主投递 `{kind:"done",id:handle}`。

#### Scenario: 异步完成
- **WHEN** 插件调用 `net.fetch`
- **THEN** 立即得到 handle，响应到达后收到 `done` 事件，再 `result(handle)` 取回

### Requirement: 版本协商
宿主 SHALL 支持 `apiVersion` 的 `[min,current]` 范围；向后兼容的新增不升版本；插件 MUST 能用 `ot.has("method")` 探测能力。

#### Scenario: 能力探测
- **WHEN** 插件调用 `ot.has("clipboard.readText")`，宿主已实现该方法
- **THEN** 返回 `true`
