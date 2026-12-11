// Package publish 提供 otp publish 命令实现。
// 生成 PR 到插件索引仓库。
package publish

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xuejike/opentools/cmd/otp/internal/config"
)

// PublishConfig 发布配置。
type PublishConfig struct {
	// 索引仓库 URL
	IndexRepo string
	// 分支
	Branch string
	// 是否创建草稿 PR
	Draft bool
}

// DefaultPublishConfig 默认发布配置。
func DefaultPublishConfig() *PublishConfig {
	return &PublishConfig{
		IndexRepo: "https://github.com/xuejike/opentools-index",
		Branch:    "main",
		Draft:     false,
	}
}

// Run 执行发布命令。
func Run(cfg *config.Config, opts *PublishConfig) error {
	if opts == nil {
		opts = DefaultPublishConfig()
	}

	// 检查清单文件
	manifestPath := "plugin.json"
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		return errors.New("plugin.json not found")
	}

	// 读取清单
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}

	var manifest map[string]interface{}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}

	pluginID, _ := manifest["id"].(string)
	version, _ := manifest["version"].(string)

	if pluginID == "" || version == "" {
		return errors.New("plugin id and version are required")
	}

	// 检查打包文件
	pkgPattern := fmt.Sprintf("dist/%s-*.otp", pluginID)
	matches, _ := filepath.Glob(pkgPattern)
	if len(matches) == 0 {
		return errors.New("no package found, run 'otp pack' first")
	}

	// 生成 PR 信息
	prInfo := map[string]interface{}{
		"title":     fmt.Sprintf("Publish %s v%s", pluginID, version),
		"body":      generatePRBody(manifest),
		"head":      fmt.Sprintf("publish/%s-%s", pluginID, version),
		"base":      opts.Branch,
		"draft":     opts.Draft,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	// 输出 PR 信息
	prJSON, _ := json.MarshalIndent(prInfo, "", "  ")
	fmt.Println("PR 信息：")
	fmt.Println(string(prJSON))

	// TODO: 实际创建 PR（需要 GitHub API）
	fmt.Printf("\n将创建 PR 到 %s\n", opts.IndexRepo)
	fmt.Println("请手动提交到索引仓库或使用 GitHub CLI")

	return nil
}

// generatePRBody 生成 PR 描述。
func generatePRBody(manifest map[string]interface{}) string {
	name, _ := manifest["name"].(string)
	version, _ := manifest["version"].(string)
	description, _ := manifest["description"].(string)
	author, _ := manifest["author"].(string)

	return fmt.Sprintf(`## 插件发布信息

**名称**: %s
**版本**: %s
**作者**: %s

**描述**: %s

### 检查清单
- [ ] 清单文件完整
- [ ] 签名验证通过
- [ ] 测试通过
- [ ] 文档更新

---
*由 otp publish 自动生成*
`, name, version, author, description)
}
