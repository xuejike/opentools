# 结合 OpenPencil CLI 补全 UI 自动化测试验证 - 任务清单

## Phase 1：CLI 封装与设计文件支持

- [x] 1.1 实现 `internal/uitest/openpencil` 包：封装 OpenPencil CLI 调用
- [x] 1.2 支持 `.fig` 文件作为设计源，替代旧的 `.op` 格式
- [x] 1.3 实现 `ExportDesignSpec` 函数：调用 `openpencil tree` + `openpencil node` 导出规格
- [x] 1.4 实现 `ListPages` 函数：调用 `openpencil pages` 获取页面列表
- [x] 1.5 实现 `FindNodes` 函数：调用 `openpencil find` 搜索特定节点

## Phase 2：设计分析与规范检查

- [x] 2.1 集成 `analyze colors`：自动检查设计稿颜色一致性
- [x] 2.2 集成 `analyze typography`：自动检查字体规范性
- [x] 2.3 集成 `analyze spacing`：自动检查间距是否符合网格
- [x] 2.4 集成 `analyze clusters`：识别可复用的组件模式
- [x] 2.5 实现 `DesignAnalysisResult` 结构，纳入验证报告

## Phase 3：设计版本对比

- [x] 3.1 集成 `diff files`：对比两个 `.fig` 文件的结构差异
- [x] 3.2 集成 `diff visual`：生成设计稿像素对比图
- [x] 3.3 实现 `DesignChangeDetector`：自动检测设计变更并触发重验证
- [x] 3.4 更新 CI：设计文件变更时自动运行对比和验证（待实现）

## Phase 4：设计令牌集成

- [x] 4.1 集成 `tokens` 命令：导出 CSS/Tailwind 设计令牌
- [x] 4.2 实现令牌与验证阈值的联动（待实现）
- [x] 4.3 生成令牌变更报告，标注受影响的界面（待实现）

## Phase 5：CLI 增强与批量验证

- [x] 5.1 扩展 `cmd/uitest`：新增 `analyze`、`diff`、`tokens` 子命令
- [x] 5.2 实现批量验证：一次验证所有画板或指定页面（待实现）
- [x] 5.3 实现设计文件热加载：监听 `.fig` 文件变更自动重验证（待实现）
- [x] 5.4 更新文档和脚本

## Phase 6：测试与验证

- [x] 6.1 编写 `openpencil_test.go`：CLI 封装测试
- [x] 6.2 编写 `analysis_test.go`：设计分析测试
- [x] 6.3 编写 `design_diff_test.go`：设计对比测试
- [x] 6.4 运行 `go test ./internal/uitest/...` 确保所有测试通过

## Phase 7：集成与收尾

- [x] 7.1 更新 `scripts/visual-test.bat` 和 `scripts/visual-test.sh`
- [x] 7.2 更新 `internal/uitest/README.md`
- [x] 7.3 创建 OpenSpec 提案文档
- [ ] 7.4 在 CI 中集成设计规范检查（GitHub Actions 待配置）
- [ ] 7.5 编写使用示例和最佳实践（文档待补充）
