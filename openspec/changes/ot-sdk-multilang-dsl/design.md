## Context
mygo-dsl 的 ViewModel 约定是“导出字段=状态、方法=动作”。三种语言写法不同，但对同一事件序列的行为必须一致。AssemblyScript 无完整闭包与反射，写法更啰嗦。

## Goals / Non-Goals
**Goals:**
- 同一待办 ViewModel 的三语言版本通过同一套一致性套件。
- 改一个字段、一个动作内改多处，界面只收到一次补丁。
- 计算属性重算足够快。

**Non-Goals:**
- 不做 Schema-first 工具与二级语言（M4）。
- 不做完整 TypeScript 与 JS 引擎。

## Decisions
1. **自动差异**：动作处理器返回后对比字段快照，合并成一次补丁。
2. **计算属性全量重算**：每个处理器后重算，M3 实测，必要时增加依赖追踪。
3. **`manual`、`Touch`、`Flush`**：对大数组等场景由作者显式控制提交时机。
4. **Rust 用过程宏做元数据，逻辑在普通库**：降低编译时间与调试难度。
5. **组件 ViewModel 的路由由 SDK 完成**：按事件的 `target` 找到实例，没有 `target` 属于视图根。

## Risks / Trade-offs
- AS 能力上限 → 若要完整 TS 需重新评估 QuickJS。
- Rust 宏调试难 → 宏只做元数据。
- 三语言示例与文档成倍增加 → 示例按同一个待办写成三语对照。
