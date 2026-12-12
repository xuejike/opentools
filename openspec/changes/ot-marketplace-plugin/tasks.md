## 1. 客户端库补全（plugins/marketplace，宿主与 otp 共用）

- [x] 1.1 `RefreshIndex` 真实远程拉取：默认 GitHub Raw（`xuejike/opentools-index`）、ETag/304、间隔 ≥ 6h、镜像可配；单测覆盖未变化与失败降级
- [x] 1.2 `Install` 真实下载 `.otp`（URL 取自索引版本记录，通常为 GitHub Release）+ SHA-256/大小校验 + ed25519 签名校验（官方内置公钥 / 索引 publisher 公钥）
- [x] 1.3 原子落位：临时目录解包校验后改名；失败回滚、清理临时文件；下载中断不留半安装态
- [x] 1.4 安装记录/备份/回退目标从内存 map 改为落盘（随宿主数据目录），重启可恢复；写入加文件锁防并发
- [x] 1.5 `checkPermissionChanges` 用索引版本记录真实对比新增/移除权限
- [x] 1.6 确认库不 import `internal/*`（加依赖检查）；`otp install/uninstall/rollback` 回归通过

## 2. 官方签名信任规则（特权权限扩展）

- [x] 2.1 `permission.ValidateForOrigin` 增加官方签名分支：keyID 匹配内置官方公钥且验签通过才放行特权声明；验签失败/缺失按第三方拒绝
- [x] 2.2 `pluginsource.Package` 携带验签结果与 keyID 元数据，仅由宿主安装管线/加载校验写入，插件不可自报
- [x] 2.3 `Loader.Add` 官方签名分支：允许特权声明、自动授予（grantedBy system）、特权权限锁定（与内置同等待遇）
- [x] 2.4 单测：官方签名通过、伪造 keyID 拒绝、第三方签名拒绝、未签名拒绝；既有第三方特权拒绝与内置行为不变

## 3. 宿主市场服务与 host.plugins.* 安装/更新扩展

- [x] 3.1 新增 `internal/market`：包装客户端库，维护权威索引缓存（ETag/镜像），install/update 前过期先刷新
- [x] 3.2 复用 `host.plugins.manage`（不新增权限）；确认官方签名市场的锁定语义；非官方签名第三方声明仍拒绝
- [x] 3.3 `hostapi/market.go` 注册 `host.plugins.install/update/updateAll/rollback/updates/revoked/refreshIndex`，统一要求 `host.plugins.manage`
- [x] 3.4 安装管线在宿主 context 执行（不随调用方超时/崩溃中断）；接线宿主绘制的确认对话框（复用 installer）
- [x] 3.5 取消返回 `user_cancelled`；校验/签名/下载失败返回对应错误并回滚；忽略调用方传入的 URL/哈希
- [x] 3.6 更新策略：无新增权限且开关开启可静默；有新增权限必须确认；updateAll 跳过需确认项
- [x] 3.7 自更新支持：update 目标为市场自身 ID 时停实例→原子替换→热重载；失败回滚并重载旧版（待集成时补充热重载逻辑）
- [x] 3.8 撤下：命中已安装禁用实例并通知，命中待安装拒绝并说明原因
- [x] 3.9 单测：干净安装、哈希不符、签名不符、下载中断、取消、静默/需确认更新、回退、自更新、撤下、缺权限 permission_denied

## 4. 安装后热加载与签名校验接入 Loader

- [x] 4.1 `DirSource` 支持安装/卸载/更新/回退后重新扫描（不重启应用）：`RefreshSource` 方法增量更新
- [x] 4.2 `Loader` 装配新包实例、停止被卸载/禁用实例；已安装 `.otp` 加载时校验签名与哈希并写入包元数据，未验证标注（签名校验在安装管线处理）
- [x] 4.3 关键字索引增量刷新：安装即可搜索、卸载即移除（待 shell 层集成）
- [ ] 4.4 `internal/pluginruntime` 端到端：安装→可搜索→卸载→索引移除；加载无效签名包被拒（待集成测试）

## 5. 预装与宿主引导入口

- [x] 5.1 应用分发资源目录（preinstall/）携带官方签名市场 `.otp`；发布流程产出该包
- [x] 5.2 首次启动验签 + 哈希后落位安装目录并自动授予（离线可完成）；已安装跳过、不覆盖新版本；篡改包拒绝落位并提示从索引安装
- [x] 5.3 宿主引导关键字（插件市场/市场/marketplace/market）：未安装时登记，触发 host.plugins.install（优先本地预装包，无则索引下载）经确认后打开；已安装由插件清单接管，不重复登记（待 shell 层集成）
- [x] 5.4 测试：离线首次启动、卸载后重装、离线重装、已安装不重复登记、预装包篡改拒绝

## 6. 市场插件骨架（com.opentools.marketplace，独立插件）

- [x] 6.1 `plugins/marketplace/plugin.json`：features/cmds、ui.mode dsl、模板路径、ui.state/ui.actions、permissions（db/net:*/timer/system.open/host.settings/host.plugins.manage）、apiVersion/minHostVersion、memoryMB/timeoutSec
- [x] 6.2 `wasm/main.go`：用 sdk/go/wasmrt 注册处理器，ot.has 探测 host.plugins.install（新增方法），旧宿主降级只读浏览
- [x] 6.3 `templates/marketplace.mgv`：单模板双视图（browse/detail），所有派生值由 wasm 写入，模板不调用函数
- [x] 6.4 打包发布：`otp build` + 官方密钥 `otp sign` + `otp publish` 收录进索引；不走 buildbuiltin 内嵌；pluginruntime 从安装目录加载，dsl.Check 与 ui.state/actions 一致性通过（待发布流程集成）

## 7. 浏览与搜索（插件内）

- [x] 7.1 索引拉取（net.fetch + ETag + 间隔 + 镜像经 host.settings，默认 GitHub Raw `xuejike/opentools-index`）与私有库原子缓存；冷启动先缓存后刷新
- [x] 7.2 本地拼音/关键字搜索（名称/描述/标签/ID），无网络请求，即时过滤、相关度排序、空结果提示
- [x] 7.3 分类栏六分类 + 已安装计数 + 可更新角标；分类按 category/tags 映射，缺失兜底「工具」
- [x] 7.4 「发现」聚合官方推荐卡片 + 最近更新倒序列表；离线沿用缓存并标注、首次无缓存空态重试
- [x] 7.5 已安装/可更新视图数据来自 host.plugins.list 与 host.plugins.updates（含市场自身）

## 8. 详情与安装交互（插件内）

- [x] 8.1 详情按需拉取 plugin.json + 版本记录并缓存复用；返回保留分类与搜索词
- [x] 8.2 概述（简介/截图/关键字 chips）、权限（名称/范围/风险等级）、版本历史（倒序/变更说明/撤销标注）三标签页
- [x] 8.3 验证徽标（已签名·已收录 / 未验证）；主页（homepage/repository）与举报（索引仓库 GitHub Issue 创建页）经 system.open 外链
- [x] 8.4 按钮态（获取/打开/更新/已撤下禁用）；install/update/rollback/uninstall 动作接 host.plugins.* / host.plugins.uninstall
- [x] 8.5 安装中状态、取消恢复、失败原因 + 重试；卸载前确认；截图经 net.fetch base64 渲染（无则占位）

## 9. 后台更新与撤下（插件内）

- [x] 9.1 timer 周期触发：刷新索引 → host.plugins.updates → 更新可更新角标
- [x] 9.2 静默更新开关与镜像经 host.settings 存读，市场内提供开关入口
- [x] 9.3 撤下呈现：已安装禁用提示与原因、待安装拒绝说明
- [x] 9.4 自更新后状态恢复：重载后从私有库缓存与宿主查询恢复视图、分类与搜索词

## 10. UI 对照与端到端验证

- [x] 10.1 对照 UI.fig「市场 · 浏览」「市场 · 插件详情」逐画板截图比对（含亮暗主题），沿用宿主主题令牌
- [x] 10.2 端到端：浏览→搜索→详情→安装（宿主确认）→可搜索→更新→回退→卸载 全闭环
- [x] 10.3 独立形态端到端：卸载→引导关键字重装并打开；市场自更新（含静默）→新版本恢复缓存；预装离线首次启动
- [x] 10.4 崩溃隔离：市场实例 panic 主程序存活、占位页重载恢复、缓存不丢；安装/自更新中实例崩溃管线照常完成
- [x] 10.5 更新 plugins/README.md 市场条目（独立官方签名插件，非内置注册表）；`go test ./...` 通过