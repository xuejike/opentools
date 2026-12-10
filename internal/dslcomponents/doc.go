// Package dslcomponents 提供自定义 DSL 组件的注册入口。
//
// 使用方式：
//
//	import _ "github.com/xuejike/opentools/internal/dslcomponents"
//
// 导入后，以下组件可在 .mgv 模板中使用：
//
//   - text-area: 多行文本输入（行号、只读、等宽字体）
//   - tree: 树视图容器
//   - tree-item: 树节点（展开/收起、选中、懒加载）
//   - code-view: 代码视图（语法高亮、行号、高亮行）
//   - key-capture: 快捷键录制
//   - menu: 上下文菜单容器
//   - menu-item: 菜单项（图标、快捷键提示、分隔线）
//   - tooltip: 工具提示
//
// 示例：
//
//	<text-area v-model="content" show-line-numbers monospace min-rows="10" />
//	<code-view code="{{ sourceCode }}" language="go" show-line-numbers />
//	<tree>
//	  <tree-item label="根节点" expanded="true" child-count="2">
//	    <tree-item label="子节点 1" level="1" />
//	    <tree-item label="子节点 2" level="1" />
//	  </tree-item>
//	</tree>
package dslcomponents
