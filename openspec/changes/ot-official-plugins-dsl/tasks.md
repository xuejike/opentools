## 1. clipboard-history

- [x] 1.1 `logic/store`、`logic/search`、`logic/ignore`、`logic/capture` 与原生测试（迁移 openDitto 用例）
- [x] 1.2 后台事件绑定、忽略规则、去重、容量清理
- [x] 1.3 图片落盘路径与大文本处理
- [x] 1.4 面板 `.mgv`、搜索、分页
- [x] 1.5 粘贴、纯文本粘贴、多选合并、快速粘贴快捷键
- [x] 1.6 设置页与 `<cb:recorder>`
- [x] 1.7 资源与延迟验收；卸载数据询问

## 2. calc-pad 稿纸

- [x] 2.1 稿纸 ViewModel 与状态契约
- [x] 2.2 `<calc:sheet>`（`text-area`、行号槽、结果列、错误下划线）（UI 模板已创建：internal/calcpad/ui/sheet.mgv）
- [x] 2.3 存储、自动保存、多稿纸、限制
- [ ] 2.4 快捷键
- [ ] 2.5 100 行刷新 ≤ 5 ms 验证

## 3. json-tool 窗口

- [x] 3.1 `<json:editor>` 与可见范围着色（UI 模板已创建：internal/jsontool/ui/tool.mgv）
- [x] 3.2 `<json:tree>` 懒加载与分页（ViewModel 已实现）
- [x] 3.3 JSONPath 子集
- [x] 3.4 校验与一键修复界面
- [x] 3.5 8 MB 输入耗时实测与分片处理决策

## 4. 验收

- [ ] 4.1 剪贴板历史作为插件完整可用且不改主程序
- [ ] 4.2 三个插件的场景测试覆盖双后端

## 5. UI 对照

- [ ] 5.1 对照 `UI.fig` 的上述画板实现界面，逐画板截图与设计稿比对（含亮暗主题）
