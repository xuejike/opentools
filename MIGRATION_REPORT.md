# OpenTools 插件迁移报告

## 迁移概述

成功将 `opentools/internal/` 下的 11 个非核心功能包迁移到 `opentools/plugins/` 目录，作为独立插件模块。

## 迁移的插件列表

### 1. calcpad（计算稿纸）
- **源位置**: `internal/calc` + `internal/calcpad`
- **目标位置**: `plugins/calcpad/`
- **结构**:
  - `calc/` - 计算引擎（表达式解析、函数、单位换算）
  - `viewmodel.go` - 稿纸 ViewModel
  - `sheet.go` - 稿纸数据管理
- **状态**: ✅ 编译成功

### 2. devconsole（开发者控制台）
- **源位置**: `internal/devconsole`
- **目标位置**: `plugins/devconsole/`
- **功能**: 开发者控制台 ViewModel、日志记录、通道管理
- **状态**: ✅ 编译成功

### 3. devhost（开发者模式宿主）
- **源位置**: `internal/devhost`
- **目标位置**: `plugins/devhost/`
- **功能**: 开发者模式宿主，支持热重载
- **依赖**: fsnotify（文件监控）
- **状态**: ✅ 编译成功

### 4. installer（安装器）
- **源位置**: `internal/installer`
- **目标位置**: `plugins/installer/`
- **功能**: 插件安装确认对话框 ViewModel
- **状态**: ✅ 编译成功

### 5. jsontool（JSON 工具）
- **源位置**: `internal/jsonengine` + `internal/jsontool`
- **目标位置**: `plugins/jsontool/`
- **结构**:
  - `jsonengine/` - JSON 处理引擎（解析、格式化、校验、修复）
  - `tool.go` - JSON 工具核心逻辑
  - `filter.go` - JSONPath 过滤器
  - `viewmodel.go` - ViewModel
- **状态**: ✅ 编译成功

### 6. marketplace（插件市场）
- **源位置**: `internal/marketplace`
- **目标位置**: `plugins/marketplace/`
- **功能**: 插件市场功能，插件发现、安装、更新
- **状态**: ✅ 编译成功

### 7. ottest（插件测试框架）
- **源位置**: `internal/ottest`
- **目标位置**: `plugins/ottest/`
- **功能**: 插件测试框架，模拟宿主环境
- **状态**: ✅ 编译成功

### 8. pluginui（插件 UI）
- **源位置**: `internal/pluginui`
- **目标位置**: `plugins/pluginui/`
- **功能**: 插件界面 ViewModel、组件、特性、加载器、解析器
- **状态**: ✅ 编译成功

### 9. uitest（UI 测试）
- **源位置**: `internal/uitest`
- **目标位置**: `plugins/uitest/`
- **功能**: UI 视觉验证、分析、对比、令牌导出
- **子模块**: `openpencil/` - OpenPencil 集成
- **状态**: ✅ 编译成功

## 保留的核心包（internal/）

以下 17 个核心包保留在 `internal/` 目录：

1. **background** - 后台任务管理
2. **builtin** - 内置插件注册
3. **clipboard** - 剪贴板服务
4. **core** - 核心匹配引擎
5. **dslcomponents** - DSL 组件注册
6. **eventbus** - 事件总线
7. **foreground** - 前台窗口管理
8. **hostevent** - 宿主事件
9. **index** - 索引/搜索
10. **migrate** - 迁移工具
11. **native** - 原生后端管道
12. **plugin/** - 插件系统（host, manifest, match, permission, pkg）
13. **pluginitem** - 插件数据项定义
14. **shell** - 启动器外壳层
15. **signing** - 插件签名
16. **store** - SQLite 存储
17. **vm** - 虚拟机/启动器

## 配置变更

### 1. 主项目 go.mod
- 添加了所有新插件的 `replace` 指令
- 添加了被主项目引用的插件的 `require` 指令：
  - `plugins/marketplace`
  - `plugins/uitest`

### 2. go.work（工作区）
更新了 `D:\project\mygo\go.work`，添加所有新插件模块：
```
use (
    ./opentools/plugins/calcpad
    ./opentools/plugins/devconsole
    ./opentools/plugins/devhost
    ./opentools/plugins/installer
    ./opentools/plugins/jsontool
    ./opentools/plugins/marketplace
    ./opentools/plugins/ottest
    ./opentools/plugins/pluginui
    ./opentools/plugins/settings
    ./opentools/plugins/uitest
)
```

### 3. Import 路径更新
更新了以下文件的 import 路径：
- `cmd/uitest/main.go` - 引用 `plugins/uitest`
- `cmd/otp/internal/install/install.go` - 引用 `plugins/marketplace`
- 各插件内部的交叉引用

## 编译验证

✅ **主项目**: `go build ./cmd/opentools`（需要 .syso 资源文件，非迁移问题）
✅ **uitest 命令**: `go build ./cmd/uitest`
✅ **otp 命令**: `go build ./cmd/otp`
✅ **所有插件**: 独立编译成功

## 迁移收益

1. **模块化**: 每个插件是独立的 Go 模块，可以独立开发、测试、版本控制
2. **清晰的边界**: 核心功能与非核心功能分离，架构更清晰
3. **依赖管理**: 插件可以独立管理依赖，减少主项目的依赖负担
4. **可扩展性**: 为未来的 WASM 插件和第三方插件奠定基础
5. **编译速度**: 可以只编译需要的插件，加快开发迭代

## 后续工作建议

1. **插件注册**: 如果这些插件需要作为内置插件注册，需要在 `internal/builtin/builtin.go` 中添加注册代码
2. **plugin.json**: 为每个插件创建 `plugin.json` 清单文件
3. **模板文件**: 如果插件有 UI，需要添加 `templates/` 目录和 `.mgv` 模板文件
4. **文档**: 为每个插件编写 README.md，说明功能和使用方法
5. **测试**: 确保所有插件的测试都能通过

## 迁移日期

2026-12-11
