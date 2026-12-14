// Package marketplace 提供插件市场功能。
package marketplace

import "errors"

// 错误定义
var (
	ErrPluginNotFound  = errors.New("plugin not found")
	ErrVersionNotFound = errors.New("version not found")
	ErrPluginRevoked   = errors.New("plugin revoked")
	ErrInvalidIndex    = errors.New("invalid index")
)
