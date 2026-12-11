---
name: openpencil-cli-uitest-integration
title: 结合 OpenPencil CLI 补全 UI 自动化测试验证
description: |
  将 OpenPencil CLI 深度集成到 uitest 模块，补全设计文件检查、
  设计令牌导出、设计版本对比、设计规范分析、.fig 文件支持等能力，
  形成从设计稿到实现验证的完整闭环。
---

# 结合 OpenPencil CLI 补全 UI 自动化测试验证

## 概述

现有 uitest 模块已具备静态一致性验证和运行时视觉验证能力，但在设计文件处理环节存在以下不足：

1. **依赖旧的 `op` CLI** - 导出脚本调用非标准的 `op` 命令
2. **缺乏 .fig 文件原生支持** - `figma.go` 仅为占位实现
3. **缺少设计变更检测** - 无法自动识别设计稿更新
4. **缺少设计规范检查** - 颜色/排版/间距规范性未自动验证
5. **缺少设计令牌集成** - 未利用设计系统的变量/令牌

本变更通过集成 OpenPencil CLI 补齐上述能力。

## 变更清单

### Phase 1：CLI 封装与设计文件支持

- [ ] 1.1 实现 `internal/uitest/openpencil` 包：封装 OpenPencil CLI 调用
- [ ] 1.2 支持 `.fig` 文件作为设计源，替代旧的 `.op` 格式
- [ ] 1.3 实现 `ExportDesignSpec` 函数：调用 `openpencil tree` + `openpencil node` 导出规格
- [ ] 1.4 实现 `ListPages` 函数：调用 `openpencil pages` 获取页面列表
- [ ] 1.5 实现 `FindNodes` 函数：调用 `openpencil find` 搜索特定节点

### Phase 2：设计分析与规范检查

- [ ] 2.1 集成 `analyze colors`：自动检查设计稿颜色一致性
- [ ] 2.2 集成 `analyze typography`：自动检查字体规范性
- [ ] 2.3 集成 `analyze spacing`：自动检查间距是否符合网格
- [ ] 2.4 集成 `analyze clusters`：识别可复用的组件模式
- [ ] 2.5 实现 `DesignAnalysisResult` 结构，纳入验证报告

### Phase 3：设计版本对比

- [ ] 3.1 集成 `diff files`：对比两个 `.fig` 文件的结构差异
- [ ] 3.2 集成 `diff visual`：生成设计稿像素对比图
- [ ] 3.3 实现 `DesignChangeDetector`：自动检测设计变更并触发重验证
- [ ] 3.4 更新 CI：设计文件变更时自动运行对比和验证

### Phase 4：设计令牌集成

- [ ] 4.1 集成 `tokens` 命令：导出 CSS/Tailwind 设计令牌
- [ ] 4.2 实现令牌与验证阈值的联动：令牌变更时重新验证
- [ ] 4.3 生成令牌变更报告，标注受影响的界面

### Phase 5：CLI 增强与批量验证

- [ ] 5.1 扩展 `cmd/uitest`：新增 `analyze`、`diff`、`tokens` 子命令
- [ ] 5.2 实现批量验证：一次验证所有画板或指定页面
- [ ] 5.3 实现设计文件热加载：监听 `.fig` 文件变更自动重验证
- [ ] 5.4 更新文档和脚本

## 验收标准

1. `openpencil info design.fig --json` 可在 CI 中运行
2. 设计规格可从 `.fig` 文件直接导出，无需中间格式
3. 设计变更能自动触发验证流程
4. 设计规范检查报告可纳入 PR 审查
5. 所有现有测试通过，新增测试覆盖新能力
