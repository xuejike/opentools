## ADDED Requirements

### Requirement: 资源预算基准
CI SHALL 在每次合并前运行基准，度量常驻内存、冷启动时间、二次呼出延迟、输入到结果延迟和安装包体积，并与保存的基线比较。

#### Scenario: 回归
- **WHEN** 任一指标比基线差 20% 以上
- **THEN** CI 失败并输出指标对比表

#### Scenario: 超出文档预算
- **WHEN** 常驻内存（无插件）超过 40 MB 或安装包超过 25 MB
- **THEN** CI 失败，并提示参考 SQLite 驱动与 MyGo 构建的备选方案
