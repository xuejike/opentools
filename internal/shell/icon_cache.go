package shell

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
)

// iconCache 图标文件缓存。
// 按 {hash}_{size}.png 存储到磁盘，避免每次启动都调用 COM 提取图标。
type iconCache struct {
	dir string
}

// newIconCache 创建图标缓存，dir 为缓存目录。
func newIconCache(dir string) *iconCache {
	_ = os.MkdirAll(dir, 0o755)
	return &iconCache{dir: dir}
}

// cacheKey 返回缓存文件名。
func (c *iconCache) cacheKey(path string, size int) string {
	h := sha256.Sum256([]byte(path))
	return hex.EncodeToString(h[:8]) + "_" + strconv.Itoa(size) + ".png"
}

// get 从缓存读取图标数据，未命中或出错返回 nil。
func (c *iconCache) get(path string, size int) []byte {
	if c == nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(c.dir, c.cacheKey(path, size)))
	if err != nil {
		return nil
	}
	return data
}

// put 将图标数据写入缓存，失败静默忽略。
func (c *iconCache) put(path string, size int, data []byte) {
	if c == nil {
		return
	}
	_ = os.WriteFile(filepath.Join(c.dir, c.cacheKey(path, size)), data, 0o644)
}
