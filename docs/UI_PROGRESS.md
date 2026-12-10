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

## 待完成

### 高优先级

#### 1. DSL 组件实现
- [ ] `text-area` - 多行文本输入（虚拟化、decorations、行号）
- [ ] `tree` / `tree-item` - 树视图
- [ ] `code-view` - 代码视图（语法高亮）
- [ ] `key-capture` - 快捷键录制
- [ ] `menu` / `menu-item` - 菜单
- [ ] `tooltip` - 工具提示

#### 2. 主面板 UI 对照
- [ ] 对照 `UI.fig` Page 1 完善主面板
- [ ] 亮暗主题支持

### 中优先级

#### 3. 同步设置 UI
- [ ] WebDAV 设置向导
- [ ] S3/Git 设置向导
- [ ] 同步状态页

#### 4. 安装与权限 UI
- [ ] 安装确认对话框
- [ ] 权限管理页

### 低优先级

#### 5. 开发者控制台 UI
- [ ] 时间线面板
- [ ] 状态树面板
- [ ] 模拟器表单

#### 6. 插件市场 UI
- [ ] 市场浏览
- [ ] 插件详情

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
```

### 修改文件
```
openspec/changes/ot-official-plugins-dsl/tasks.md  # 更新任务状态
```

## 下一步

1. **实现缺失的 DSL 组件**
   - 优先实现 `text-area`（JSON 工具和稿纸都需要）
   - 然后实现 `tree`（JSON 工具树视图）

2. **验证 UI 模板**
   - 使用 `mygo-dsl preview` 预览模板
   - 对照设计稿调整样式

3. **实现 ViewModel 绑定**
   - 将 ViewModel 与 UI 模板连接
   - 测试数据流

4. **继续其他界面**
   - 同步设置
   - 安装与权限
   - 开发者控制台

## 技术说明

### OpenPencil CLI 使用
```bash
# 导入 Figma 文件
op import:figma docs/UI.fig

# 查看页面列表
op page list --file docs/UI.op

# 导出布局
op layout --file docs/UI.op --depth 3 --pretty > docs/ui-layout.json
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
