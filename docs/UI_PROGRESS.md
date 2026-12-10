# UI 开发进度报告

**日期**: 2026-12-10
**状态**: 进行中

## 已完成

### 1. 设计稿导入 ✅
- [x] 安装 OpenPencil CLI (`@zseven-w/openpencil`)
- [x] 导入 `UI.fig` 为 `UI.op` (8 页, 20 画板)
- [x] 导出布局数据到 `ui-layout.json`
- [x] 创建实现计划 `UI_IMPLEMENTATION_PLAN.md`

### 2. JSON 工具 UI ✅
- [x] 创建 UI 模板: `internal/jsontool/ui/tool.mgv`
  - 标题栏（宿主绘制）
  - 工具栏（格式化、压缩、校验、排序键、修复）
  - 文本/树视图切换
  - 输入/输出双栏布局
  - 底栏状态显示
- [x] 创建 ViewModel: `internal/jsontool/viewmodel.go`
  - 输入解析与验证
  - 格式化/压缩/排序/修复
  - 树节点构建
  - 统计信息

### 3. 计算稿纸 UI ✅
- [x] 创建 UI 模板: `internal/calcpad/ui/sheet.mgv`
  - 标题栏（稿纸名称编辑）
  - 工具栏（新建/保存/打开/清空）
  - 行号槽 + 表达式输入 + 结果列
  - 多稿纸切换
  - 底栏统计
- [x] 创建 ViewModel: `internal/calcpad/viewmodel.go`
  - 稿纸管理
  - 行计算与错误处理
  - 变量追踪
  - 自动保存

### 4. 插件界面 UI ✅
- [x] 创建列表模式模板: `internal/pluginui/ui/plugin-list.mgv`
  - 子输入框 + 结果列表
  - 选中高亮 + 操作提示
- [x] 创建 DSL 模式模板: `internal/pluginui/ui/plugin-dsl.mgv`
  - 插件自定义 UI 渲染
  - 列表项管理（添加/完成/删除）
  - 页脚统计
- [x] 创建 ViewModel: `internal/pluginui/viewmodel.go`
  - ListViewModel（列表模式）
  - DSLViewModel（DSL 模式）

### 5. 安装确认 UI ✅
- [x] 创建模板: `internal/installer/ui/install-confirm.mgv`
  - 警告条（未验证插件）
  - 插件信息展示
  - 权限列表（带风险等级）
  - 确认勾选 + 操作按钮
- [x] 创建 ViewModel: `internal/installer/viewmodel.go`
  - 权限项管理
  - 安装条件检查

### 6. 开发者控制台 UI ✅
- [x] 创建模板: `internal/devconsole/ui/console.mgv`
  - 顶栏（插件选择、连接状态、内存、录制）
  - 标签页（时间线/状态树/权限/资源/数据库/日志）
  - 时间线（过滤 + 列表 + 详情）
  - 状态树（可编辑 + 高亮补丁）
  - 模拟器（触发/故障注入）
- [x] 创建 ViewModel: `internal/devconsole/viewmodel.go`
  - 事件管理与过滤
  - 状态树节点
  - 故障注入定义
  - 内存/重载时间更新

### 7. 插件市场 UI ✅
- [x] 创建模板: `internal/marketplace/ui/marketplace.mgv`
  - 左侧分类导航
  - 搜索栏
  - 官方推荐 + 最近更新
  - 插件详情（概述/权限/版本历史）
- [x] 创建 ViewModel: `internal/marketplace/viewmodel.go`
  - 分类管理
  - 搜索过滤
  - 详情展示

### 8. 同步设置 UI ✅
- [x] 创建模板: `internal/syncwebdav/ui/sync-settings.mgv`
  - 左侧设置导航
  - 同步向导（选择后端 → 配置 → 测试 → 口令）
  - WebDAV/S3/Git 后端选择
  - 连接测试 + 结果展示
  - 通用/快捷键/插件/权限/开发者/关于占位
- [x] 创建 ViewModel: `internal/syncwebdav/viewmodel.go`
  - 设置项管理
  - 同步向导步骤
  - 连接测试模拟

### 9. 快速处理面板 UI ✅
- [x] 创建模板: `internal/shell/ui/quick-process.mgv`
  - 搜索框 + 引擎切换
  - 结果列表（选中高亮 + 操作提示）
  - 空态引擎列表
  - 底部快捷键提示
- [x] 创建 ViewModel: `internal/vm/quickprocess.go`
  - 引擎信息
  - 结果查询
  - 行样式

## 待完成

### 高优先级

#### 1. DSL 组件实现 ✅
- [x] `text-area` - 多行文本输入（行号、只读、等宽字体）
- [x] `tree` / `tree-item` - 树视图（展开/收起、选中、懒加载）
- [x] `code-view` - 代码视图（语法高亮、行号、高亮行）
- [x] `key-capture` - 快捷键录制
- [x] `menu` / `menu-item` - 上下文菜单（图标、快捷键提示、分隔线）
- [x] `tooltip` - 工具提示

#### 2. 主面板 UI 完善 ✅
- [x] 对照 `UI.fig` Page 1 完善主面板
  - [x] 搜索栏（搜索图标 + 输入框 + 插件标签）
  - [x] 结果列表（分组标题 + 结果项 + 选中高亮 + 操作提示）
  - [x] 底部栏（↑↓ 选择 | Enter 打开 | Tab 操作菜单 | openTools）
  - [x] 亮暗主题支持（使用 theme 变量）

### 中优先级

#### 3. 同步设置完善 ✅
- [x] S3 配置表单（Endpoint、Region、Access Key、Secret Key、Bucket、前缀）
- [x] Git 配置表单（仓库地址、分支、认证方式、令牌/SSH、目录）
- [x] 同步口令设置页（口令输入、确认、强度指示）
- [x] 同步状态页（连接状态、同步信息、操作按钮）

## 文件清单

### 新增文件
```
docs/
├── UI.op                    # OpenPencil 设计稿
├── ui-layout.json           # 布局数据
└── UI_IMPLEMENTATION_PLAN.md # 实现计划

internal/jsontool/
├── ui/tool.mgv              # JSON 工具 UI 模板
└── viewmodel.go             # JSON 工具 ViewModel

internal/calcpad/
├── ui/sheet.mgv             # 计算稿纸 UI 模板
└── viewmodel.go             # 计算稿纸 ViewModel

internal/pluginui/
├── ui/plugin-list.mgv       # 插件列表模式模板
├── ui/plugin-dsl.mgv        # 插件 DSL 模式模板
└── viewmodel.go             # 插件界面 ViewModel

internal/installer/
├── ui/install-confirm.mgv   # 安装确认对话框模板
└── viewmodel.go             # 安装确认 ViewModel

internal/devconsole/
├── ui/console.mgv           # 开发者控制台模板
└── viewmodel.go             # 开发者控制台 ViewModel

internal/marketplace/
├── ui/marketplace.mgv       # 插件市场模板
└── viewmodel.go             # 插件市场 ViewModel

internal/syncwebdav/
├── ui/sync-settings.mgv     # 同步设置模板
└── viewmodel.go             # 同步设置 ViewModel

internal/shell/
└── ui/quick-process.mgv     # 快速处理面板模板

internal/vm/
└── quickprocess.go          # 快速处理 ViewModel

internal/dslcomponents/
├── components.go            # 自定义 DSL 组件实现
└── doc.go                   # 组件使用文档
```

### 修改文件
```
openspec/changes/ot-official-plugins-dsl/tasks.md  # 更新任务状态
```

## 技术说明

### OpenPencil CLI 使用
```bash
# 导入 Figma 文件
op import:figma docs/UI.fig

# 查看页面列表
op page list --file docs/UI.op

# 导出指定页面布局
op layout --file docs/UI.op --page figma-page-0 --depth 4 --pretty
```

### DSL 模板语法
- `<template name="...">` - 定义模板
- `<shortcuts>` - 快捷键定义
- `v-model` - 双向绑定
- `:prop` - 动态属性
- `@event` - 事件处理
- `v-if` / `v-else` - 条件渲染
- `v-for` - 列表渲染

### ViewModel 约定
- 导出字段自动绑定到模板
- `On<Field>Changed()` 方法在字段变化时调用
- 方法可直接在模板中调用
- 指针直连宿主状态，避免每帧同步
