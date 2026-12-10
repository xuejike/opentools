## 1. Go dsl 模式

- [ ] 1.1 字段快照与自动差异、合并补丁
- [ ] 1.2 计算属性与每处理器后重算；实测并决定是否做依赖追踪
- [ ] 1.3 `On<字段>Changed`、`manual`、`Touch`、`Flush`
- [ ] 1.4 `v-model` 无回声

## 2. 组件 ViewModel

- [ ] 2.1 `mount/props/unmount` 生命周期
- [ ] 2.2 `target` 路由与本地状态补丁
- [ ] 2.3 `Emit` 与参数限制
- [ ] 2.4 `otp gen` 支持组件 ViewModel

## 3. Rust SDK

- [ ] 3.1 运行时与 ABI 绑定
- [ ] 3.2 过程宏（元数据）
- [ ] 3.3 模板与示例
- [ ] 3.4 一致性套件通过

## 4. TS（AS）SDK

- [ ] 4.1 运行时与 ABI 绑定
- [ ] 4.2 list 与 dsl ViewModel（按 M2 可行性结论）
- [ ] 4.3 模板、示例、体积基线（TS 的组件 ViewModel 与 `otp migrate` 按 `docs/14` 推迟到 M4，不在本变更）
- [ ] 4.4 一致性套件通过

## 5. 一致性

- [ ] 5.1 套件扩展到组件事件序列
- [ ] 5.2 同一待办三语言对照示例与文档
