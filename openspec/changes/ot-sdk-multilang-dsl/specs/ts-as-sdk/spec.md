## ADDED Requirements

### Requirement: AssemblyScript 子集
TS SDK SHALL 以 AssemblyScript 子集实现；文档 MUST 明确它不是完整 TypeScript，不支持的语言特性清单随 SDK 发布。

#### Scenario: 文档
- **WHEN** 作者查阅 TS SDK 文档
- **THEN** 能看到与 TypeScript 的差异清单

### Requirement: list 与 dsl ViewModel
TS SDK SHALL 支持 `list` 与 `dsl` 模式 ViewModel；写法由可行性验证决定（装饰器，或基类加手写注册表）。

#### Scenario: 待办
- **WHEN** 用 TS SDK 写同一个待办 ViewModel
- **THEN** 通过一致性套件

### Requirement: 体积与资源
TS SDK 的示例插件 SHALL 在体积与内存上有记录的基线，并写入文档。

#### Scenario: 基线
- **WHEN** 构建待办示例
- **THEN** 输出体积记录在文档中
