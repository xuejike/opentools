# UI 实现计划

## 设计稿概览

从 `UI.fig` 导入的设计稿包含 8 个页面：

| 页面 | 名称 | 画板数 | 对应任务 |
|------|------|--------|----------|
| figma-page-0 | 08 JSON 工具 | 4 | ot-official-plugins-dsl 3.1-3.2 |
| figma-page-1 | 07 计算稿纸 | 3 | ot-official-plugins-dsl 2.2 |
| figma-page-2 | 06 插件市场 | 2 | ot-marketplace-signing 6.1 |
| figma-page-3 | 05 开发者控制台 | 2 | ot-dev-console 5.1 |
| figma-page-4 | 04 安装与权限 | 2 | ot-background-host-events 5.1 |
| figma-page-5 | 03 同步设置 | 3 | ot-sync-core-webdav 7.1 / ot-sync-s3-git 6.1 |
| figma-page-6 | 02 插件界面 | 2 | ot-dsl-plugin-ui 7.1 |
| figma-page-7 | Page 1 (主面板) | 2 | ot-launcher-core 10.6 |

## 实现优先级

### P0 - 核心界面

1. **主面板** (Page 1)
   - 搜索栏
   - 结果列表
   - 底部栏（快捷键提示）

2. **插件界面** (02)
   - 插件窗口框架
   - 标题栏（宿主绘制）
   - 工具栏
   - 内容区

### P1 - 官方插件 UI

3. **JSON 工具** (08)
   - 文本视图（输入/输出）
   - 树视图 + JSONPath
   - 错误与修复视图
   - 快速处理主面板

4. **计算稿纸** (07)
   - 稿纸编辑区
   - 结果列
   - 行号槽

### P2 - 设置与权限

5. **同步设置** (03)
   - WebDAV 设置向导
   - S3/Git 设置向导
   - 同步状态页

6. **安装与权限** (04)
   - 安装确认对话框
   - 权限管理页

### P3 - 高级功能

7. **开发者控制台** (05)
   - 时间线面板
   - 状态树面板
   - 模拟器表单

8. **插件市场** (06)
   - 市场浏览
   - 插件详情

## 需要实现的 DSL 组件

根据设计稿，需要实现以下组件：

### 已实现 ✅
- `text`, `icon`, `image`
- `button`, `switch`, `tabs`
- `text-input`, `number-input`
- `list`, `scroll`, `column`, `row`
- `divider`, `popover`, `modal`

### 待实现 🔨
- `rich-text` - 富文本显示
- `text-area` - 多行文本输入（虚拟化、decorations）
- `key-capture` - 快捷键录制
- `pointer-area` - 指针区域
- `menu`, `menu-item` - 菜单
- `tooltip` - 工具提示
- `tree`, `tree-item` - 树视图
- `code-view` - 代码视图（带行号、语法高亮）

## 实现步骤

### 第一阶段：核心组件
1. 实现 `text-area` 组件（支持行号、错误下划线）
2. 实现 `tree` / `tree-item` 组件
3. 实现 `code-view` 组件

### 第二阶段：主面板 UI
1. 创建 `ui/panel.mgv` 对照设计稿
2. 实现搜索栏、结果列表、底部栏
3. 亮暗主题支持

### 第三阶段：JSON 工具 UI
1. 创建 `plugins/json-tool/ui.mgv`
2. 实现文本视图、树视图、错误修复视图
3. 工具栏按钮与快捷键

### 第四阶段：其他界面
1. 计算稿纸 UI
2. 同步设置 UI
3. 安装与权限 UI
4. 开发者控制台 UI

## 设计稿文件

- 原始文件：`docs/UI.fig`
- OpenPencil 文件：`docs/UI.op`
- 布局数据：`docs/ui-layout.json`

## 主题

设计稿包含亮色和暗色两种主题，使用 `ui.Theme` 切换。
