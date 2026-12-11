// Package clipapi 实现 ot 的 clipboard.* 宿主方法。
// 方法与权限在注册处声明，插件按需申请；剪贴板内容属于敏感数据，
// 日志中不记录读写的内容。
package clipapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xuejike/opentools/internal/plugin/host"
)

// 权限名（见 docs/07-security.md）。
const (
	PermRead  = "clipboard.read"
	PermWrite = "clipboard.write"
)

// maxTextBytes 单次写入文本上限，防止插件塞满剪贴板。
const maxTextBytes = 4 * 1024 * 1024

// Clipboard 是宿主提供的系统剪贴板能力。
type Clipboard interface {
	ReadText() string
	WriteText(text string)
}

// Register 向分发器注册 clipboard.* 方法。
func Register(d *host.EnhancedDispatcher, cb Clipboard) {
	d.RegisterSpec(host.MethodSpec{
		Name: "clipboard.readText",
		Perm: PermRead,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			return map[string]string{"text": cb.ReadText()}, nil
		},
	})
	d.RegisterSpec(host.MethodSpec{
		Name: "clipboard.writeText",
		Perm: PermWrite,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}
			if len(req.Text) > maxTextBytes {
				return nil, errors.New("文本超过 4 MB 上限")
			}
			cb.WriteText(req.Text)
			return map[string]bool{"ok": true}, nil
		},
	})
}
