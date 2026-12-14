package marketplace

import "time"

// Plugin 插件信息。
type Plugin struct {
	// 插件 ID
	ID string `json:"id"`

	// 名称
	Name string `json:"name"`

	// 描述
	Description string `json:"description"`

	// 作者
	Author string `json:"author"`

	// 主页
	Homepage string `json:"homepage,omitempty"`

	// 仓库
	Repository string `json:"repository,omitempty"`

	// 许可证
	License string `json:"license,omitempty"`

	// 标签
	Tags []string `json:"tags,omitempty"`

	// 版本列表
	Versions []*Version `json:"versions"`

	// 最新版本
	LatestVersion string `json:"latestVersion"`

	// 下载数
	Downloads int `json:"downloads"`

	// 评分
	Rating float64 `json:"rating"`

	// 创建时间
	CreatedAt time.Time `json:"createdAt"`

	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`

	// npm 包名（用于从 npm registry 获取更新）
	NpmPackage string `json:"npm,omitempty"`

	// 图标
	Icon string `json:"icon,omitempty"`

	// 是否推荐
	Featured bool `json:"featured,omitempty"`

	// 权限列表
	Permissions []string `json:"permissions,omitempty"`

	// 下载地址
	Download string `json:"download,omitempty"`
}

// Version 版本信息。
type Version struct {
	// 版本号
	Version string `json:"version"`

	// 发布时间
	PublishedAt time.Time `json:"publishedAt"`

	// 下载 URL
	URL string `json:"url"`

	// 文件大小
	Size int64 `json:"size"`

	// 哈希
	Hash string `json:"hash"`

	// 签名
	Signature string `json:"signature,omitempty"`

	// 签名密钥 ID
	KeyID string `json:"keyId,omitempty"`

	// 变更日志
	Changelog string `json:"changelog,omitempty"`

	// 最低宿主版本
	MinHostVersion string `json:"minHostVersion,omitempty"`

	// 权限
	Permissions []string `json:"permissions,omitempty"`

	// 是否已撤销
	Revoked bool `json:"revoked,omitempty"`

	// 撤销原因
	RevokeReason string `json:"revokeReason,omitempty"`
}
