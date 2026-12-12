## Context

- `ot-marketplace-signing` 已定义签名（ed25519）、GitHub 索引仓库 `xuejike/opentools-index`（`index.json` + `plugins/<id>/…`，包文件由开发者托管于 GitHub Release 等）、`otp sign/publish/install/verify` 与客户端行为（ETag 拉取、本地搜索、安装回滚、静默更新、撤下）。
- `plugins/marketplace` 目前是宿主侧 Go 模块：`Index`/`Client`/`UpdateChecker`/`RevokedList` 与 `ViewModel` 已成形，但远程拉取、下载安装、安装记录均为占位（内存 map + TODO），仅被 `cmd/otp/internal/install` 使用。
- 内置 wasm 插件链路已成熟（`docs/17` §9）：`plugin.json + templates/*.mgv + wasm/`，`scripts/buildbuiltin` 自动发现，`net.fetch`（含 `bodyBase64`）、`db.*`、`timer.*`、`host.plugins.*`、`host.settings.*`、`system.open` 均可用。settings 插件是参照样板。
- 特权权限现状：`permission.ValidateForOrigin` 只放行 `OriginBuiltin`；`docs/17` §4.3「或签名公钥属于官方密钥列表」分支**尚未实现**。`internal/signing` 已有 `OfficialPublicKey`/`IsOfficialKey(keyID)`；`Loader.Add` 仅对内置来源自动授予并锁定特权权限，其余来源登记为待授权。
- `docs/17` 未完成项：安装目录扫描只在启动时进行，安装/卸载后的热更新、`.otp` 签名校验未接入 `Loader`。
- `UI.fig`「06 插件市场」两块画板：
  - **市场 · 浏览**（960×680）：左侧分类栏（发现/工具/开发/翻译·语言/图片·媒体/效率，分隔线后「已安装」计数、「可更新」角标）；右侧搜索框（支持拼音）、「官方推荐」卡片行（图标、名称、作者·版本、简介、状态徽标、获取/打开按钮）、「最近更新」列表（图标、名称、简介、版本·日期、获取/更新按钮）。
  - **市场 · 插件详情**（960×680）：返回头（chevron-left + 插件市场）；插件头（72×72 图标、名称、「已签名 · 已收录」徽标、作者·ID·许可证·包大小、获取按钮）；标签页（概述/权限/版本历史）；概述（简介、截图预览、关键字 chips）；右侧栏（需要的权限：名称、范围说明、风险等级 低/中/高；版本与更新时间、最低宿主版本、主页·举报链接）。
- 安全约束（`docs/07`）：授权/安装确认界面必须由宿主绘制；下载与校验属于信任链，不能交给插件。

## Goals / Non-Goals

**Goals:**

- 用户在应用内完成浏览 → 搜索 → 详情 → 安装 → 更新 → 回退 → 卸载的完整闭环。
- 市场成为**独立插件**：官方签名 `.otp`、不内嵌主程序，与第三方插件同一条加载路径；可卸载、可独立更新（含自更新），崩溃只影响自身。
- 安装信任链（下载、哈希、签名、确认、回滚）全部在宿主，与 `otp` 共用同一客户端库。
- 补齐 `docs/17` 的安装后热加载与 `.otp` 签名校验缺口。
- 界面对照 `UI.fig` 两块画板（含亮暗主题）。

**Non-Goals:**

- 不自建市场站点、不做下载统计/评分（`docs/09` 明确后续再评估；现有 `Downloads`/`Rating` 字段仅展示索引提供的值）。
- 不做插件发布界面（发布走 `otp publish` PR 流程）。
- 不改动索引仓库结构与签名格式（`ot-marketplace-signing` 已定）。
- 不做侧载本地 `.otp` 的图形入口（命令行 `otp install` 已覆盖；宿主加载时的「未验证」标注仍生效）。
- 设置插件里的插件管理页不迁移、不合并。

## Decisions

### D1. 插件/宿主分工：UI 与索引浏览在 wasm，信任链在宿主

- **插件**（`com.opentools.marketplace`）：索引拉取（`net.fetch`）、私有库缓存、拼音搜索、分类/推荐/最近更新、详情展示、已安装与可更新汇总；安装/更新/回退只发起 `host.plugins.*` 调用并呈现结果。
- **宿主**（`internal/market` + `hostapi/market.go`）：维护权威索引缓存；执行下载 → SHA-256 → ed25519 → 宿主绘制确认（复用 `plugins/installer` 的授权界面）→ 原子安装 → 保留上一版本；失败回滚。
- 备选①「插件下载字节后经 `host.plugins.install` 交给宿主」：否决——插件无法写安装目录，且下载/校验脱离与 otp 共用的信任路径，宿主仍需重验，徒增一次大字节跨 ABI 传输。
- 备选②「全部逻辑留宿主，插件只做薄 UI」：否决——违背 `docs/17`/README 的 wasm 化方向与 settings 先例（逻辑在插件、宿主只暴露能力）；搜索/浏览无需特权。
- 安装解析**从不信任插件传来的 URL/哈希**：`host.plugins.install` 只收 `{id, version?}`，宿主用自己的权威索引解析版本记录；记录过期时先刷新。

### D2. 双索引缓存，各司其职；源为 GitHub 仓库

市场索引仓库是 **GitHub 仓库 `xuejike/opentools-index`**（`docs/09`），不自建站点：

- **默认源**：GitHub Raw，`https://raw.githubusercontent.com/xuejike/opentools-index/main/index.json`；详情数据同理拉取 `plugins/<id>/plugin.json`、`publisher.json`、`versions/*.json`。GitHub Raw 支持 `ETag`/`If-None-Match`（304），满足条件请求；注意其 CDN 有约 5 分钟缓存延迟，合并后客户端最迟下次刷新可见，属可接受范围。
- **包文件**：`.otp` 由开发者自行托管，版本记录的 `url` 通常指向 **GitHub Release** 附件；宿主按索引记录下载，不限定域名。
- **镜像**：GitHub 访问受限的网络可经 `host.settings` 配置镜像（Raw 代理/CDN 镜像），插件与宿主读同一配置键；镜像只替换源前缀，路径结构不变。
- **频率**：间隔 ≥ 6 小时 + ETag，正常每设备每天 ≤ 4 次条件请求，远低于 Raw 的滥用阈值；手动刷新不受间隔限制但 SHALL 有去抖。

插件缓存（私有 db KV）服务浏览与搜索；宿主缓存服务安装解析与更新检查。静态 JSON 体积很小，双份拉取成本可忽略；换来的是信任边界清晰。宿主在 install/update 前若缓存过期 MUST 先刷新，保证撤销与权限差异判断基于最新索引。

### D3. 安装调用语义：宿主上下文执行，插件同步等待

- `host.plugins.install` 的管线在**宿主自己的 context** 中执行，不随调用方 wasm 实例的超时/崩溃而中断；安装是原子的（临时目录解包 → 校验 → 目录改名落位），任何一步失败回滚，不留半安装状态。
- 插件侧同步等待结果（`timeoutSec: 120`，与 settings 一致）；等待期间界面显示「安装中」。用户取消返回 `user_cancelled`；宿主超时/管线失败返回对应错误，插件展示并允许重试。
- 若插件实例在等待中崩溃或超时，管线照常完成；插件重载后经 `host.plugins.list` 与 `host.plugins.updates` 恢复真实状态。
- 备选「异步任务 + 轮询」：交互更复杂，当前包体积小（数百 KB～数 MB）、120 秒足够，推迟到有真实需求时再做。

### D4. 权限集

`db`、`net:*`、`timer`、`system.open`、`host.settings`、`host.plugins.manage`。**不新增权限**：安装/更新类方法并入现有 `host.plugins.manage`（评审决定）。

- `net:*`：镜像地址用户可配、截图与包文件由开发者任意托管，无法预先限定域名（与 settings 的 `net:*` 同理）。
- `host.plugins.manage`：覆盖插件全生命周期——既有列表/启停/启用禁用/卸载/授权撤销，加上本次扩展的 `install/update/updateAll/rollback/updates/revoked/refreshIndex`。市场插件以官方签名身份持有（D9 规则扩展），特权权限锁定。
- **合并的代价与缓解**：settings 等既有 `host.plugins.manage` 持有者随之获得潜在的安装/静默更新能力（其界面不暴露）。缓解：静默更新开关**默认关闭**；有新增权限必须宿主确认；下载、验签、落位全在宿主，确认界面宿主绘制；权限授予/撤销有持久化审计。
- `system.open`：详情页「主页 · 举报」外链。
- `timer`：后台更新检查（周期与索引刷新对齐，≥ 6 小时）。

### D5. 热加载与签名校验接入 Loader

安装/卸载/更新/回退成功后，宿主重新扫描 `DirSource`：新包装配实例、被卸载/禁用的实例停止、关键字索引增量刷新，全程不重启应用。已安装 `.otp` 加载时校验签名与哈希：官方插件用内置公钥，第三方用索引 `publisher.json` 登记的公钥；未签名/未收录标注「未验证」（沿用 `ot-marketplace-signing` 规则）。这是 `docs/17` 未完成项的落地，也是安装闭环成立的前提。

### D6. 界面结构：单模板双视图

`templates/marketplace.mgv` 一个模板，`view` 状态切换 `browse` / `detail`（与 settings 的单模板多 section 模式一致）：

- 状态树（`ui.state` 声明，全部由 wasm 写入，模板不调用函数）：`view`、`category`、`categories`（含已安装计数、可更新角标数）、`searchText`、`featured`、`recent`、`results`、`loading`、`offline`、`notice`、`detail`（图标/名称/徽标/ meta/简介/截图/关键字/权限列表含风险等级/版本历史/最低宿主版本/主页与举报 URL）、`detailTab`、`installState`（idle/installing/installed/failed/cancelled）、`updates`。
- 动作（`ui.actions`）：`selectCategory`、`openDetail`、`backToBrowse`、`setDetailTab`、`install`、`update`、`updateAll`、`rollback`、`uninstall`、`refresh`、`openExternal`；搜索框 `v-model` 回写 `searchText` 触发本地过滤。
- 分类映射：索引 `category`/`tags` → 画板的六个分类；「发现」为默认聚合视图（官方推荐 + 最近更新）；「已安装」「可更新」为过滤视图，数据来自 `host.plugins.list` 与 `host.plugins.updates`。
- 按钮态：未安装「获取」、已安装最新「打开」、有更新「更新」、被撤下「已撤下」（禁用）；详情页徽标「已签名 · 已收录」/「未验证」。
- 截图：索引声明的截图 URL 经 `net.fetch`（base64）渲染；无截图显示占位。若 `<image>` 原语不支持 base64 数据源，则扩展宿主原语的数据 URL 支持（见 Open Questions）。
- 权限风险等级（低/中/高）查宿主权限表（`permission` 的 Risk 定义），插件经 `host.plugins.permissions` 与索引版本记录合成展示。

### D7. 更新与撤下策略

- `timer` 周期触发：刷新索引 → `host.plugins.updates` 取待更新与权限差异 → 更新「可更新」角标。
- 静默更新：仅当**无新增权限**且设置开关开启时由宿主直接执行；有新增权限 MUST 弹宿主确认（列出新增/移除权限），用户同意后才更新。开关与镜像经 `host.settings` 存读，设置插件无需新增页面（市场插件内提供开关入口）。
- 每次更新保留上一版本包与其数据；`host.plugins.rollback` 一键恢复。
- 撤下：索引 `revoked` 命中已安装插件 → 宿主禁用实例并通知（`system.notify` 由插件转发呈现），市场界面显示撤下原因；命中待安装版本 → 拒绝安装并说明原因。

### D8. 客户端库补全（宿主与 otp 共用）

`plugins/marketplace` 保留为纯 Go 库并补全：`RefreshIndex` 真实 HTTP（ETag/镜像/间隔）、`Install` 真实下载 + SHA-256 + 签名校验 + 解包落位、安装记录/备份/回退目标从内存 map 改为落盘（JSON 或 SQLite，随宿主数据目录）、`checkPermissionChanges` 用索引版本记录真实对比。`otp install/uninstall/rollback` 与宿主 `internal/market` 走同一实现，行为一致。库不 import `internal/*`（保持可被 wasm 侧纯逻辑包复用与单测）。

### D9. 独立分发：官方签名的已安装插件，不内嵌主程序

市场是**独立插件**，交付形态为官方签名的 `.otp`，来源 `OriginInstalled`，经安装目录由 `DirSource` 加载——与第三方插件完全同一条路径，不走 `scripts/buildbuiltin`/go:embed。理由：界面可独立迭代、不必随主程序发版；可卸载、可更新；市场管线被市场自己 dogfood。

- **特权权限规则扩展**（落实 `docs/17` §4.3 官方密钥分支）：`permission.ValidateForOrigin` 与 `Loader.Add` 增加「官方签名」信任分支——包签名经内置官方公钥验证（`signing.IsOfficialKey` + 验签通过）的已安装插件，允许声明特权权限，并按内置同等待遇自动授予（`grantedBy: system`）、特权权限锁定。`Package` 携带验签结果与 keyID 元数据，由安装管线/加载时写入；**验签失败或缺失一律按第三方对待**（声明特权即拒绝）。官方公钥内置在宿主，信任锚不依赖索引。
- **预装**：应用分发携带官方签名的市场 `.otp`（资源目录，如 `preinstall/`，非 go:embed）。首次启动宿主验签后落位安装目录并自动授予，全程离线可完成；已安装则跳过。预装包版本落后于索引时，由后台更新按正常策略跟进。
- **宿主引导入口**：市场可被卸载。未安装时宿主注册引导关键字「插件市场/市场/marketplace/market」，触发 `host.plugins.install com.opentools.marketplace`（优先本地预装包，无则从索引下载）并经宿主确认安装，完成后打开；已安装时由插件清单的关键字接管，引导不重复登记。引导逻辑在宿主（`internal/shell`），不是插件。
- **自更新**：`host.plugins.update` 支持市场自身 ID：宿主停掉市场实例 → 原子替换包 → 热重载新实例。管线在宿主 context 执行（D3），实例被停不中断安装；插件重载后从私有库缓存与 `host.plugins.list`/`host.plugins.updates` 恢复界面状态。失败回滚到上一版本并重载。
- **发布流程**：`otp build` → 官方密钥 `otp sign` → `otp publish` 收录进索引仓库 `plugins/com.opentools.marketplace/`；CI 校验与第三方一致。
- 备选①「内嵌内置插件」：否决——无法独立迭代，与独立插件要求冲突；但保留 buildbuiltin 能力作为紧急回退手段（见 Migration）。
- 备选②「首次启动从索引下载」：否决——离线首次启动不可用；预装包解决。

## Risks / Trade-offs

- [双缓存短暂不一致：插件显示可安装，宿主索引已撤下] → 安装前宿主强制刷新权威索引；以宿主结果为准，插件呈现拒绝原因。
- [确认对话框长时间挂着，插件等待超时] → 管线在宿主 context 执行（D3），超时只影响等待方；实例崩溃不影响安装原子性。
- [安装目录并发写（应用与 otp 同时安装）] → 落位用「临时目录 + 原子改名」，安装记录写入加文件锁；冲突时后到者失败并提示重试。
- [wasm 体积：拼音库 + JSON 解析] → 拼音用轻量映射表（复用启动器搜索已有实现思路），不引大型分词库；插件不含 net/http（走 net.fetch），体积预计远小于 settings。
- [截图渲染依赖 image 原语能力] → 先验证 `<image>` 对 base64/数据 URL 的支持，不支持则在 dsl-host-primitives 侧扩展；首版可先占位，不阻塞安装闭环。
- [热加载牵动 Loader/关键字索引，回归面大] → 以 `internal/pluginruntime` 端到端测试覆盖安装→可搜索→卸载→索引移除；保留启动时全量扫描作为兜底。
- [官方签名信任分支被滥用（伪造 keyID 绕过特权校验）] → 信任判定必须同时满足 keyID 匹配内置官方公钥**且** ed25519 验签通过，元数据只能由宿主安装管线/加载校验写入，插件不可自报；单测覆盖伪造 keyID、无效签名、缺失签名三种拒绝路径。
- [安装/更新并入 host.plugins.manage 后，settings 等持有者获得潜在安装/静默更新能力] → 已接受的取舍（D4）：静默更新默认关闭、新增权限必须宿主确认、信任链全在宿主；若未来出现第三方管理界面需求，再评估拆分独立权限。
- [预装包与索引版本不一致、或预装包被篡改] → 首次落位前强制验签 + 哈希；篡改包拒绝落位并提示从索引安装；版本落后由后台更新跟进。
- [市场自更新时实例被停，用户正在操作] → 管线宿主 context 执行 + 原子替换；重载后恢复缓存与状态；失败自动回滚重载旧版。
- [UI.fig 画板存在对比度/栅格告警（describe 已列出）] → 实现沿用宿主主题令牌，不照抄告警色值；视觉比对任务中与设计侧确认修正。

## Migration Plan

1. 先落宿主侧信任规则与管线：权限层官方签名分支（`ValidateForOrigin`/`Loader.Add`/Package 元数据）→ 客户端库补全 → `internal/market` → `host.plugins.*` → 热加载；`otp` 回归测试保证命令行行为不变，第三方特权拒绝行为不变。
2. 再落预装与引导：分发资源目录携带官方签名 `.otp`，首次启动落位；宿主引导关键字（未安装时）与插件关键字（已安装时）互斥接管。
3. 最后落插件本体（骨架 → 浏览/搜索 → 详情/安装交互 → 后台更新 → 自更新），`otp build/sign/publish` 收录进索引。
4. 无数据迁移：市场插件私有库为新建；安装记录落盘格式首版定死，旧内存占位无存量数据。
5. 回滚策略：独立插件出现严重问题时，可临时用 `scripts/buildbuiltin` 把市场回退为内嵌分发（代码路径保留，内置来源天然持有特权权限），宿主 `host.plugins.*` 与引导逻辑不变；移除安装目录中的市场包即回到引导入口状态。

## Open Questions

- `<image>` 原语当前是否接受 base64/数据 URL？需要在实现前用 `dsl/ext` 验证；若不支持，扩展点放在宿主原语而非插件自定义组件。
- 索引 `index.json` 的 `category` 字段枚举是否已覆盖画板六分类？若索引未定枚举，首版按 `tags` 映射并在索引 Schema 中补充建议值（不改已有字段语义）。

## Resolved Questions

- **「举报」跳转目标**：索引仓库即 GitHub 仓库，举报 SHALL 打开索引仓库的 GitHub Issue 创建页（`https://github.com/xuejike/opentools-index/issues/new`，有 Issue 模板时带 `template=` 参数），由客户端按仓库地址拼接，不写入索引展示信息、不改索引格式。「主页」打开插件 `plugin.json` 的 `homepage`（缺省用 `repository`）。