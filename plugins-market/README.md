# 插件市场源码

本目录存放已从内置移至插件市场的插件源码。这些插件不再内嵌到主程序中，
用户需要通过「插件市场」安装使用。

## 目录结构

| 插件 | ID | 说明 |
|---|---|---|
| calcpad | `com.opentools.calcpad` | 逐行计算稿纸，十进制精确运算 |
| clipboard | `com.opentools.clipboard` | 剪贴板历史，数据存插件私有 KV |
| jsontool | `com.opentools.jsontool` | JSON 格式化/压缩/校验/修复/树视图 |
| lifecycle-demo | `com.opentools.plugindemo` | 综合功能演示插件（生命周期、插件间函数、KV 存储等） |
| marketplace | `com.opentools.marketplace` | 插件市场：浏览、安装、更新、回退插件 |
| scheduler | `com.opentools.scheduler` | 定时任务中心，管理所有插件的定时任务 |

## 迁移原因

这些插件从 `plugins/` 目录移出，原因：

1. **减小主程序体积**：内置插件以 wasm 形式嵌入，每个插件约 5-12 MB
2. **按需安装**：不是所有用户都需要这些功能，让用户自行选择
3. **独立更新**：市场插件可以独立于主程序更新

## 开发说明

这些插件的源码仍然保留在本仓库中，便于维护和发布到市场。
开发流程与内置插件相同：

```bash
# 编译单个插件为 wasm（调试用）
cd plugins-market/<name>
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
```

发布到市场时，需要：
1. 编译 wasm 产物
2. 打包为 `.otp` 格式（含签名）
3. 上传到插件市场服务器

## 关联目录

- `plugins/` — 仍为内置的插件（settings、devconsole）
- `plugins/dev/` — 开发者工具插件（仅 dev 模式加载）
