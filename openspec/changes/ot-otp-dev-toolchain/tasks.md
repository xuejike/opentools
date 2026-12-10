## 1. CLI 骨架

- [x] 1.1 `cmd/otp` 命令框架与 `otp.toml` 解析
- [x] 1.2 `otp init` 与 Go/TinyGo 模板（含 VS Code 与 GoLand 调试配置）
- [x] 1.3 `otp check`（清单、模板、契约、`--wasm-compat`）
- [x] 1.4 `otp build`、`otp pack`

## 2. dev 宿主

- [x] 2.1 开发者模式开关与 dev 通道（命名管道）
- [x] 2.2 目录加载、DEV 徽标、独立数据目录、权限提示
- [x] 2.3 热重载规则（源码、模板、清单、构建失败保留）
- [x] 2.4 `--standalone` 与单实例锁
- [x] 2.5 终端版时间线（`--trace`）与日志

## 3. native 后端

- [x] 3.1 管道协议实现与统一分发器接入
- [x] 3.2 `OT_DEV_ADDR`、进程拉起与重启、重放 `enter`
- [x] 3.3 `--wait-debugger` 与超时挂起

## 4. 模拟与测试

- [x] 4.1 `otp emit` 全部触发类型
- [x] 4.2 `otp.dev.json` 假宿主与故障注入
- [x] 4.3 `ottest` 包与断言
- [x] 4.4 场景文件格式、`otp test` 与后端矩阵
- [x] 4.5 `--ui-only` 预览与多套 mock 切换

## 5. 示例与验收

- [x] 5.1 示例插件 `hello`、`translate`、`text-tool`
- [x] 5.2 验收：5 条命令、5 分钟路径；改代码 1–2 s；模板 < 300 ms
