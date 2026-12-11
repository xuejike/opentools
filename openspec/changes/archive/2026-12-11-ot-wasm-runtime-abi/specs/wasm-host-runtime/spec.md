## ADDED Requirements

### Requirement: 懒加载与编译缓存
宿主 SHALL 在指令命中后才实例化插件，并 MUST 按 wasm 内容哈希使用磁盘编译缓存。

#### Scenario: 二次启动
- **WHEN** 同一插件第二次被触发
- **THEN** 不重新编译 wasm，实例化耗时低于首次

### Requirement: 单线程与串行调用
每个插件 SHALL 只有一个实例；宿主对同一实例的调用 MUST 串行，不可重入。

#### Scenario: 并发事件
- **WHEN** 实例正在处理 `ot_on_search` 时又来了一个事件
- **THEN** 新事件排队，等前一个调用返回后再投递

### Requirement: 资源限制
宿主 SHALL 用 `memoryMB` 限制线性内存，单次调用默认超时 3 s，`call` 每插件每秒最多 1000 次，单个 JSON 消息最大 4 MB。

#### Scenario: 超时
- **WHEN** 一次 `ot_on_enter` 运行超过 3 s
- **THEN** 实例被终止，宿主记录日志，下次触发重新实例化

#### Scenario: 内存超限
- **WHEN** 插件分配内存超出 `memoryMB`
- **THEN** 分配 trap，实例终止，宿主不受影响

#### Scenario: 频率超限
- **WHEN** 插件一秒内发起超过 1000 次 `call`
- **THEN** 超出的调用返回 `limit_exceeded`

### Requirement: 生命周期
面板隐藏时宿主 SHALL 调用 `ot_on_exit` 并冻结实例；空闲 30 s 后 MUST 关闭实例释放内存。

#### Scenario: 空闲卸载
- **WHEN** 实例 30 s 内没有任何调用
- **THEN** 实例被关闭，内存释放，下次触发重新加载

### Requirement: WASI 沙箱
WASI SHALL 只预打开 `/assets`（只读）与插件私有数据目录，不开放环境变量、命令行参数与其他路径。

#### Scenario: 读取越界路径
- **WHEN** 插件通过 WASI 打开 `/etc/passwd` 或 `C:\Windows`
- **THEN** 打开失败
