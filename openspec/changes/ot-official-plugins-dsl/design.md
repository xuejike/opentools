## Context
宿主只提供原语，高层组件由插件自带。图片与大文本不进入 wasm 线性内存。`text-area` 着色依赖“可见范围上报、插件计算、回传 decorations”的往返。

## Goals / Non-Goals
**Goals:**
- clipboard-history 后台实例 ≤ 32 MB，无 CPU 占用；记录一条文本 ≤ 5 ms；面板呼出到可见 ≤ 100 ms。
- calc-pad 内存 ≤ 16 MB，100 行刷新 ≤ 5 ms。
- json-tool 单次输入 ≤ 8 MB，树视图节点 ≤ 20 万。

**Non-Goals:**
- 不做汇率联网、JSONPath 过滤表达式（M4）。
- 不让三个插件依赖宿主的专用组件。

## Decisions
1. **clipboard-history 不缓存历史**：面板显示时只查询前 50 项，搜索分页。
2. **图片只记录路径**：宿主落盘，插件不读入线性内存；文本只读前 4 KB 做搜索。
3. **粘贴还原由宿主一次写入多格式**：`writeFormats`，避免 wasm 搬运大数据。
4. **calc-pad 稿纸防抖 500 ms 写库，关闭面板时立即写**。
5. **json-tool 树视图懒加载**：只建顶层索引，展开时才解析子节点。
6. **着色按可见范围上下各预算 2 页**，大文件分块。

## Risks / Trade-offs
- `text-area` 着色首屏闪烁 → 保留上一次着色、预算两页；不达标时请求宿主增加内置词法着色。
- 8 MB JSON 超时 → 分片处理，定时事件继续，界面显示进度。

## UI 参考

设计稿：`opentools/docs/UI.fig`（Figma 文件）。界面的布局、间距、配色与亮暗主题以设计稿为准；设计稿与文档描述不一致时，先确认再实现。

- 页面「07 计算稿纸」
  - 画板「计算稿纸 · 亮色」
  - 画板「计算稿纸 · 暗色」
- 页面「08 JSON 工具」
  - 画板「JSON 工具 · 文本视图 · 亮色」
  - 画板「JSON 工具 · 树视图 + JSONPath · 暗色」
  - 画板「JSON 工具 · 错误与修复 · 亮色」

设计稿没有 clipboard-history 的界面，该插件先按 `docs/plugins/clipboard-history.md` 的 `.mgv` 草图实现，补稿后再对照。
