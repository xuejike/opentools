# OpenTools 插件目录

本目录包含所有内置插件。每个插件都是独立的 Go 模块，可以独立开发和编译。

## 目录结构

```
plugins/
├── settings/           # 设置插件
│   ├── go.mod          # 独立的 Go 模块
│   ├── otp.toml        # 插件配置
│   ├── plugin.json     # 插件清单
│   ├── plugin.go       # 插件入口
│   ├── viewmodel.go    # ViewModel
│   └── templates/      # DSL 模板
│       ├── settings.mgv
│       └── sync.mgv
└── README.md           # 本文件
```

## 插件开发

### 1. 创建新插件

```bash
mkdir plugins/my-plugin
cd plugins/my-plugin
```

### 2. 初始化 Go 模块

```go
// go.mod
module github.com/xuejike/opentools/plugins/my-plugin

go 1.23

require (
    github.com/egoist/mygo v0.0.0
    github.com/xuejike/opentools v0.0.0
)

replace github.com/egoist/mygo => ../../mygo
replace github.com/xuejike/opentools => ../..
```

### 3. 创建插件入口

```go
// plugin.go
package myplugin

import (
    "embed"
    "io/fs"

    "github.com/xuejike/opentools/internal/plugin/manifest"
)

//go:embed templates/*
var templateFS embed.FS

func Manifest() *manifest.Manifest {
    return &manifest.Manifest{
        ID:      "com.example.myplugin",
        Name:    "我的插件",
        Version: "1.0.0",
        Features: []manifest.Feature{
            {
                Code:    "my-feature",
                Explain: "我的功能",
                Cmds: []manifest.Cmd{
                    {Type: "keyword", Match: "我的插件", Label: "我的插件"},
                },
                UI: &manifest.UI{
                    Mode:      "dsl",
                    Templates: []string{"templates/main.mgv"},
                    View:      "main",
                },
            },
        },
    }
}

func Templates() fs.FS {
    return templateFS
}
```

### 4. 注册到主程序

在 `internal/builtin/builtin.go` 中添加：

```go
import "github.com/xuejike/opentools/plugins/my-plugin"

func List() []Plugin {
    return []Plugin{
        // ... 其他插件
        {
            Manifest: myplugin.Manifest(),
            Templates: myplugin.Templates(),
            ViewModelFactory: func(db *store.DB) interface{} {
                return myplugin.NewViewModel(db)
            },
        },
    }
}
```

### 5. 更新主项目 go.mod

```
require github.com/xuejike/opentools/plugins/my-plugin v0.0.0

replace github.com/xuejike/opentools/plugins/my-plugin => ./plugins/my-plugin
```

## 插件类型

### 内置插件

编译进主程序，通过 `internal/builtin` 注册。适合核心功能。

### WASM 插件（计划中）

独立编译为 WASM，运行时加载。适合第三方扩展。

## 插件清单 (plugin.json)

```json
{
  "id": "com.example.plugin",
  "name": "插件名称",
  "version": "1.0.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "features": [...],
  "permissions": [...]
}
```

## 构建命令

```bash
# 构建所有插件
cd plugins/settings && go build ./...

# 构建主程序（包含所有内置插件）
cd ../.. && go build -o opentools.exe ./cmd/opentools
```

## 现有插件

| 插件 | 说明 | 关键字 |
|------|------|--------|
| settings | 设置和同步 | 设置、同步设置 |
