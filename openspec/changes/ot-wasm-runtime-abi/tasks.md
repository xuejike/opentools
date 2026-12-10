## 1. 前置验证

- [x] 1.1 验证 TinyGo `wasmexport` 最低版本与 `encoding/json` 可用范围，写入文档
- [x] 1.2 最小 wazero 宿主原型：加载 reactor 模块并调用导出

## 2. 运行时

- [x] 2.1 `internal/plugin/host`：实例管理、懒加载、磁盘编译缓存
- [x] 2.2 串行调用队列与单线程保证
- [x] 2.3 内存限制、3 s 超时、`call` 限流、消息大小限制
- [x] 2.4 生命周期：`ot_on_exit` 冻结、空闲 30 s 卸载
- [x] 2.5 WASI 只预打开 `/assets` 与私有目录

## 3. ABI v1

- [x] 3.1 导出调用封装与 `ot_alloc`/`ot_free` 往返
- [x] 3.2 导入 `call`、`result`、`log`，`result` 缓冲协商
- [x] 3.3 统一分发器接口（与 native 管道共用），错误格式与错误码
- [x] 3.4 同步/异步调用与 `done` 事件
- [x] 3.5 版本协商与 `ot.has`
- [x] 3.6 ABI 与管道共用的消息 Schema

## 4. list 模式

- [x] 4.1 子输入框与 `ot_on_search`
- [x] 4.2 `results` 导入与原生虚拟列表渲染
- [x] 4.3 `select`、`alt-select`、快捷操作投递

## 5. 测试

- [x] 5.1 用 TinyGo 编译的测试插件覆盖导出导入
- [x] 5.2 超时、内存、频率、空闲卸载的集成测试

## 6. UI 对照

- [ ] 6.1 对照 `UI.fig` 的上述画板实现界面，逐画板截图与设计稿比对（含亮暗主题）
