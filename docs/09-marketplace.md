# 09 插件市场（Git 索引）

不自建站点。市场是一个 **Git 索引仓库**（建议 `xuejike/opentools-index`），客户端拉取其中的静态 JSON，包文件由开发者自己托管（GitHub Release 等）。收录通过 PR 审核。

## 索引仓库结构

```
opentools-index/
├─ index.json                  汇总（id、名称、最新版本、摘要、分类、更新时间）
├─ plugins/
│  └─ dev.example.weather/
│     ├─ plugin.json           展示信息：名称、描述、作者、主页、截图、标签
│     ├─ publisher.json        开发者公钥（ed25519）与联系方式
│     └─ versions/
│        ├─ 0.1.0.json
│        └─ 0.2.0.json
├─ schema/                     各 JSON 的 Schema，PR 校验使用
└─ .github/workflows/validate.yml
```

`versions/0.2.0.json`：

```json
{
  "version": "0.2.0",
  "apiVersion": 1,
  "minHostVersion": "0.2.0",
  "url": "https://github.com/example/weather/releases/download/v0.2.0/weather-0.2.0.otp",
  "sha256": "…",
  "signature": "…",
  "size": 183422,
  "permissions": ["db", "net:wttr.in"],
  "notes": "修复城市名为空时的崩溃",
  "date": "2027-01-10"
}
```

## 收录流程

1. 首次：开发者 PR 新增 `plugins/<id>/`（`plugin.json`、`publisher.json`），维护者审核名称、描述、权限合理性与许可证。
2. 之后每个版本：`otp publish` 自动生成 PR，只新增 `versions/<ver>.json`。
3. 索引 CI 自动校验：
   - 下载 `.otp`，核对 SHA-256、大小、签名（用 `publisher.json` 的公钥）。
   - 解包后核对 `plugin.json` 的 `id`、`version`、`permissions` 与索引记录一致；`apiVersion` 受支持。
   - 对比上一版本的权限：**新增权限**时给 PR 打 `permission-change` 标签，需维护者人工确认。
   - 基础静态检查：体积、`otp check`、禁止的权限组合（如 `clipboard.watch` + 任意 `net:*`）需特别审核。
4. 维护者合并后，客户端下次刷新即可看到。

## 客户端行为

| 行为 | 说明 |
|---|---|
| 拉取 | 启动后异步拉取 `index.json`，带 ETag，间隔不低于 6 小时；使用 GitHub Raw/CDN，可配置镜像 |
| 搜索 | 本地对 `index.json` 做拼音/关键字搜索，不请求服务端 |
| 安装 | 下载 `url` → 校验哈希与签名 → 展示权限确认 → 安装；失败回滚 |
| 更新 | 后台检查；无新增权限则可静默更新（用户可关闭），有新增权限必须确认 |
| 回滚 | 保留上一版本一份，更新后异常可一键回退 |
| 侧载 | 本地 `.otp` 未收录或未签名时标注“未验证”，需显式允许 |
| 撤下 | 索引新增 `revoked` 列表（插件 ID + 版本 + 原因），客户端禁用并提示 |

## 开发者与密钥

- `publisher.json` 登记公钥；换钥需旧钥签名的轮换声明或维护者人工审核。
- 同一插件 ID 只能由登记过的公钥发布。
- 官方插件由项目自己的密钥签名，公钥内置在宿主里。

## 治理

- 许可证：插件需声明许可证；闭源插件可收录，但需如实标注权限与来源。
- 举报与撤下：Issue 模板 + 维护者可快速撤下（`revoked`）。
- 索引仓库本身 MIT；插件各自协议。

## 后续

M4 实现基础流程；规模变大后再评估自建站点与下载统计，索引格式保持兼容。
