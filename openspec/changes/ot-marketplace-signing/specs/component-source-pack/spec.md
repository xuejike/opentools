## ADDED Requirements

### Requirement: 复制进插件
`otp add ui/<组件>` SHALL 把所选组件的模板与 ViewModel 代码复制进 `ui/components/vendor/`，命名空间 MUST 沿用插件自己的，版本锁定并随插件一起打包签名。

#### Scenario: 添加 key-recorder
- **WHEN** 在插件 `todo` 中执行 `otp add ui/key-recorder`
- **THEN** 出现 `<todo:key-recorder>` 可用，宿主没有新增任何组件

### Requirement: 不跨插件共享
组件库 SHALL 以源码包形式存在，MUST NOT 要求宿主提供组件或运行时共享。

#### Scenario: 两个插件各带一份
- **WHEN** 两个插件都添加了同一个组件
- **THEN** 各自包内独立存在，互不影响
