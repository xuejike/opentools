// Package pluginsource 统一插件来源与加载。
//
// 内置插件（go:embed 内嵌）与已安装插件（磁盘目录）都表示为 Package，
// 由 Loader 以同一条路径实例化、授权、监督；二者的差别只有 Origin。
package pluginsource

import (
	"fmt"
	"io/fs"
	"path"
	"sort"

	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/plugin/permission"
)

// Package 是一个可加载的插件包。
type Package struct {
	// Manifest 是解析后的清单。
	Manifest *manifest.Manifest
	// Origin 来源，决定可申请的权限范围与是否可卸载。
	Origin permission.Origin
	// Wasm 懒读取 wasm 字节，避免未使用的插件占用内存。
	Wasm func() ([]byte, error)
	// Files 是插件包根目录（含 templates/、assets/），用于加载 .mgv 模板。
	Files fs.FS

	// SignatureVerified 表示签名已验证（由宿主安装管线/加载校验写入）。
	SignatureVerified bool
	// KeyID 是签名密钥 ID（由宿主安装管线/加载校验写入）。
	KeyID string
	// OfficialSigned 表示是否为官方签名（keyID 匹配官方公钥且验签通过）。
	// 仅由宿主写入，插件不可自报。
	OfficialSigned bool
}

// ID 返回插件 ID。
func (p Package) ID() string { return p.Manifest.ID }

// Source 是插件包的来源。
type Source interface {
	// List 返回该来源下的全部插件包。单个插件损坏不应导致整体失败，
	// 应跳过并通过 errs 返回。
	List() (pkgs []Package, errs []error)
}

// fsSource 从 fs.FS 的 <root>/<id>/ 子目录读取插件包。
type fsSource struct {
	fsys   fs.FS
	root   string
	origin permission.Origin
}

// NewEmbedSource 创建内置插件来源：fsys 通常是 //go:embed 的 embed.FS，
// root 是其中存放各插件目录的路径（如 "assets"）。
func NewEmbedSource(fsys fs.FS, root string) Source {
	return &fsSource{fsys: fsys, root: root, origin: permission.OriginBuiltin}
}

// NewDirSource 创建磁盘来源：dir 下每个子目录是一个插件（plugin.json + wasm）。
func NewDirSource(fsys fs.FS, origin permission.Origin) Source {
	return &fsSource{fsys: fsys, root: ".", origin: origin}
}

func (s *fsSource) List() ([]Package, []error) {
	entries, err := fs.ReadDir(s.fsys, s.root)
	if err != nil {
		return nil, []error{fmt.Errorf("读取插件目录 %q 失败: %w", s.root, err)}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	var (
		pkgs []Package
		errs []error
	)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := path.Join(s.root, e.Name())
		sub, err := fs.Sub(s.fsys, dir)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		pkg, err := loadPackage(sub, s.origin)
		if err != nil {
			errs = append(errs, fmt.Errorf("插件 %s: %w", e.Name(), err))
			continue
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs, errs
}

// loadPackage 从插件根目录读取清单并校验。
func loadPackage(root fs.FS, origin permission.Origin) (Package, error) {
	data, err := fs.ReadFile(root, "plugin.json")
	if err != nil {
		return Package{}, fmt.Errorf("缺少 plugin.json: %w", err)
	}
	m, verrs := manifest.ParseWithCustomData(data)
	if m == nil {
		if len(verrs) > 0 {
			return Package{}, verrs[0]
		}
		return Package{}, fmt.Errorf("清单解析失败")
	}
	if err := permission.ValidateForOrigin(origin, m.Permissions, false); err != nil {
		return Package{}, err
	}

	main := m.Main
	if main == "" {
		main = "plugin.wasm"
	}
	return Package{
		Manifest: m,
		Origin:   origin,
		Files:    root,
		Wasm: func() ([]byte, error) {
			return fs.ReadFile(root, main)
		},
	}, nil
}
