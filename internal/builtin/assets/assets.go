// Package assets 内嵌随主程序分发的内置 wasm 插件。
//
// 目录布局：<id>/plugin.json、<id>/plugin.wasm、<id>/templates/*.mgv。
// 这些文件由 scripts/build-builtin.ps1 从 plugins/<name>/ 生成，不提交到仓库；
// 目录为空时主程序仍可构建，只是没有对应的内置插件。
package assets

import "embed"

//go:generate go run ../../../scripts/buildbuiltin

// FS 是内置插件包的根文件系统，插件位于 "." 之下的各子目录。
//
//go:embed all:*
var FS embed.FS
