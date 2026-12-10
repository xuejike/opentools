## ADDED Requirements

### Requirement: 状态补丁语义
`state_set` SHALL 按 JSON Merge Patch 合并到状态树，`null` 删除键，数组整体替换；同一帧内的多次补丁 MUST 合并，超过 60 次/秒的补丁合并后再渲染。

#### Scenario: 合并
- **WHEN** 插件先后提交 `{"a":1}` 与 `{"b":2}` 于同一帧
- **THEN** 状态树为 `{a:1,b:2}`，只渲染一次

#### Scenario: 删除键
- **WHEN** 提交 `{"a":null}`
- **THEN** 状态树中不再有键 `a`

### Requirement: 事件回传
用户点击 `@click="remove(i)"` SHALL 投递 `{kind:"action",name:"remove",args:[i]}`；`v-model` 修改 MUST 先更新宿主状态树再投递 `{kind:"change",name,value}`。

#### Scenario: v-model
- **WHEN** 用户在绑定 `query` 的输入框里输入 `abc`
- **THEN** 状态树 `query` 先变为 `abc`，随后插件收到 `change` 事件

#### Scenario: 无回声
- **WHEN** 插件收到 `change` 后写回相同的值
- **THEN** 不引起额外的重新渲染循环

### Requirement: 模板加载隔离
模板 SHALL 从 `.otp` 内的 `fs.FS` 加载，只允许相对路径且不得越出包根，不得访问网络；加载 MUST 使用 `WithoutGlobals()` 并只开放宿主原语白名单。

#### Scenario: 越界资源
- **WHEN** 模板引用 `<image src="../../x.png">`
- **THEN** 加载报错，行列指向该标签

#### Scenario: 全局注册表隔离
- **WHEN** 两个插件各自加载模板
- **THEN** 彼此的组件注册表互不可见

### Requirement: 动态位图
状态里的资源句柄 SHALL 能被 `image :handle` 显示，句柄指向插件私有目录的文件。

#### Scenario: 缩略图
- **WHEN** 状态里 `thumb` 为私有目录下的 PNG 路径
- **THEN** `image :handle="thumb"` 显示该图片

### Requirement: 名字校验
`otp check` SHALL 对照 `ui.state` 与 `ui.actions` 校验模板里的变量与动作名。

#### Scenario: 拼写错误
- **WHEN** 模板引用了未声明的状态键 `itmes`
- **THEN** 打包期报错并提示相近名字 `items`
