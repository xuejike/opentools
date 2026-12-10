## 1. 验证

- [ ] 1.1 TinyGo 下 goroutine、`reflect`、`encoding/json` 的可用范围验证并记录
- [ ] 1.2 AssemblyScript 闭包与装饰器可行性验证并记录（供 M3 的 TS SDK 决策）

## 2. 规范与 IDL

- [ ] 2.1 `sdk/spec/naming.json` 与类型向量，与 mygo-dsl 实际实现逐条核对
- [ ] 2.2 变更跟踪规范与事件序列测试集
- [ ] 2.3 `sdk/idl/host.api.json` 导出与 CI 漂移检查
- [ ] 2.4 `otp sdk-conformance` 命令

## 3. Go SDK

- [ ] 3.1 ABI 绑定：内存往返、`call`/`result`、日志
- [ ] 3.2 异步 handle 与回调映射
- [ ] 3.3 Builder API
- [ ] 3.4 `list` 模式 ViewModel
- [ ] 3.5 由 IDL 生成的类型化 Host API 封装
- [ ] 3.6 TinyGo 构建模板与示例

## 4. otp gen

- [ ] 4.1 解析 ViewModel 结构体（`go/ast`），生成字段表与动作表
- [ ] 4.2 生成 `state.schema.json`、`mock.json` 骨架、处理器骨架
- [ ] 4.3 不支持形态的错误规则
- [ ] 4.4 `otp check` 契约校验
