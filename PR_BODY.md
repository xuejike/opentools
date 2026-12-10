## 问题

之前的 `v-if` 使用了不支持的语法（`<v-if condition="...">` 或 `<v-if v-if="...">`），导致条件渲染未生效。

## 修复

将 `v-if` 直接应用到每个需要条件渲染的元素上：
- `<divider v-if="resultCount() > 0" />`
- `<list v-if="resultCount() > 0" ...>`
- `<row v-if="resultCount() > 0" ...>`

## 效果

无搜索结果时，面板只显示输入框，内容区域完全隐藏。
