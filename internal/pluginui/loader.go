// Package pluginui 提供模板加载功能。
package pluginui

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/xuejike/mygo-dsl/dsl"
)

// TemplateLoader 模板加载器。
type TemplateLoader struct {
	// 插件文件系统
	fs fs.FS
	
	// 插件 ID
	pluginID string
	
	// 允许的模板目录
	allowedDirs []string
	
	// 原语白名单
	primitiveWhitelist map[string]bool
	
	// 已加载的模板
	templates map[string]*dsl.Document
	
	// 资源句柄映射
	handles map[string]string
}

// NewTemplateLoader 创建模板加载器。
func NewTemplateLoader(fsys fs.FS, pluginID string) *TemplateLoader {
	return &TemplateLoader{
		fs:                 fsys,
		pluginID:           pluginID,
		allowedDirs:        []string{"ui", "templates", "components"},
		primitiveWhitelist: defaultPrimitives(),
		templates:          make(map[string]*dsl.Document),
		handles:            make(map[string]string),
	}
}

// defaultPrimitives 返回默认原语白名单。
func defaultPrimitives() map[string]bool {
	return map[string]bool{
		// 布局
		"grid":    true,
		"stack":   true,
		"split":   true,
		"box":     true,
		"padding": true,
		"center":  true,
		
		// 输入
		"text-input":   true,
		"text-area":    true,
		"select":       true,
		"segmented":    true,
		"slider":       true,
		"checkbox":     true,
		"radio":        true,
		"switch":       true,
		"date-picker":  true,
		"color-picker": true,
		
		// 显示
		"text":       true,
		"rich-text":  true,
		"image":      true,
		"icon":       true,
		"progress":   true,
		"badge":      true,
		"tag":        true,
		"avatar":     true,
		
		// 交互
		"button":      true,
		"link":        true,
		"menu":        true,
		"menu-item":   true,
		"popover":     true,
		"tooltip":     true,
		"dialog":      true,
		"drawer":      true,
		
		// 数据展示
		"list":     true,
		"table":    true,
		"tree":     true,
		"tabs":     true,
		"tab":      true,
		"collapse": true,
		"panel":    true,
		
		// 特殊
		"key-capture":  true,
		"pointer-area": true,
		"scroll":       true,
	}
}

// Load 加载模板文件。
func (l *TemplateLoader) Load(path string) (*dsl.Document, error) {
	// 验证路径
	if err := l.validatePath(path); err != nil {
		return nil, err
	}
	
	// 检查缓存
	if doc, ok := l.templates[path]; ok {
		return doc, nil
	}
	
	// 加载模板
	doc, err := dsl.Load(l.fs, []string{path}, nil)
	if err != nil {
		return nil, fmt.Errorf("加载模板失败: %w", err)
	}
	
	// 缓存
	l.templates[path] = doc
	
	return doc, nil
}

// LoadMultiple 加载多个模板文件。
func (l *TemplateLoader) LoadMultiple(paths []string) ([]*dsl.Document, error) {
	var docs []*dsl.Document
	
	for _, path := range paths {
		doc, err := l.Load(path)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	
	return docs, nil
}

// validatePath 验证路径安全性。
func (l *TemplateLoader) validatePath(path string) error {
	// 清理路径
	cleanPath := filepath.Clean(path)
	
	// 检查路径穿越
	if strings.Contains(cleanPath, "..") {
		return ErrPathTraversal
	}
	
	// 检查是否在允许的目录中
	inAllowedDir := false
	for _, dir := range l.allowedDirs {
		if strings.HasPrefix(cleanPath, dir+"/") || cleanPath == dir {
			inAllowedDir = true
			break
		}
	}
	
	// 也允许根目录下的 .mgv 文件
	if !inAllowedDir && strings.HasSuffix(cleanPath, ".mgv") {
		inAllowedDir = true
	}
	
	if !inAllowedDir {
		return fmt.Errorf("template path not in allowed directories: %s", path)
	}
	
	return nil
}

// WithoutGlobals 返回不带全局变量的配置。
func (l *TemplateLoader) WithoutGlobals() *TemplateLoader {
	// 创建新实例，不继承全局配置
	return &TemplateLoader{
		fs:                 l.fs,
		pluginID:           l.pluginID,
		allowedDirs:        l.allowedDirs,
		primitiveWhitelist: l.primitiveWhitelist,
		templates:          make(map[string]*dsl.Document),
		handles:            make(map[string]string),
	}
}

// SetPrimitiveWhitelist 设置原语白名单。
func (l *TemplateLoader) SetPrimitiveWhitelist(primitives map[string]bool) {
	l.primitiveWhitelist = primitives
}

// IsPrimitiveAllowed 检查原语是否在白名单中。
func (l *TemplateLoader) IsPrimitiveAllowed(name string) bool {
	return l.primitiveWhitelist[name]
}

// RegisterHandle 注册资源句柄。
func (l *TemplateLoader) RegisterHandle(handle, resourcePath string) {
	l.handles[handle] = resourcePath
}

// ResolveHandle 解析资源句柄。
func (l *TemplateLoader) ResolveHandle(handle string) (string, bool) {
	path, ok := l.handles[handle]
	return path, ok
}

// GetLoadedTemplates 获取已加载的模板列表。
func (l *TemplateLoader) GetLoadedTemplates() []string {
	paths := make([]string, 0, len(l.templates))
	for path := range l.templates {
		paths = append(paths, path)
	}
	return paths
}

// ClearCache 清除模板缓存。
func (l *TemplateLoader) ClearCache() {
	l.templates = make(map[string]*dsl.Document)
}

// ListTemplates 列出可用的模板文件。
func (l *TemplateLoader) ListTemplates() ([]string, error) {
	var templates []string
	
	for _, dir := range l.allowedDirs {
		err := fs.WalkDir(l.fs, dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // 忽略错误
			}
			if !d.IsDir() && strings.HasSuffix(path, ".mgv") {
				templates = append(templates, path)
			}
			return nil
		})
		if err != nil {
			// 目录不存在，忽略
			continue
		}
	}
	
	return templates, nil
}
