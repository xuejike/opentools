## ADDED Requirements

### Requirement: 索引拉取
插件 SHALL 在启动后异步经 `net.fetch` 拉取 `index.json`，携带 ETag；刷新间隔 MUST 不低于 6 小时（手动刷新除外）。市场索引仓库为 GitHub 仓库 `xuejike/opentools-index`，默认源 SHALL 为其 GitHub Raw 地址（`raw.githubusercontent.com/xuejike/opentools-index/main/index.json`）；镜像地址 SHALL 可经 `host.settings` 配置，镜像只替换源前缀、路径结构不变。拉取失败 MUST NOT 阻塞界面，沿用本地缓存并标注离线。

#### Scenario: 默认源
- **WHEN** 用户未配置镜像
- **THEN** 从索引仓库的 GitHub Raw 地址拉取 `index.json` 与详情数据

#### Scenario: ETag 未变化
- **WHEN** 到达刷新周期且服务端返回 304（ETag 未变）
- **THEN** 插件沿用本地缓存，不重写缓存内容

#### Scenario: 配置镜像
- **WHEN** 用户在设置中把镜像改为自定义地址（如 GitHub Raw 代理）
- **THEN** 下次拉取使用该镜像替换源前缀，路径结构不变，无需重启插件

#### Scenario: 拉取失败
- **WHEN** 网络不可用导致拉取失败
- **THEN** 界面继续展示缓存内容并标注离线，不弹阻断性错误

### Requirement: 本地缓存
索引 SHALL 缓存到插件私有库（`db.kv`），含 ETag 与拉取时间。重启后 MUST 先加载缓存再异步刷新，保证冷启动即有内容。缓存写入 MUST 原子，避免读到半截 JSON。

#### Scenario: 冷启动
- **WHEN** 应用重启后打开市场
- **THEN** 立即显示上次缓存的插件列表，随后后台刷新

#### Scenario: 首次无缓存
- **WHEN** 首次安装且尚无缓存、网络也不可用
- **THEN** 显示空态与重试入口，不崩溃

### Requirement: 本地搜索
搜索 MUST 完全在本地对缓存索引执行，支持名称、描述、标签、插件 ID 的关键字与拼音匹配，MUST NOT 产生任何网络请求。搜索 SHALL 随输入即时过滤，结果按相关度排序。

#### Scenario: 拼音搜索
- **WHEN** 用户输入「tianqi」
- **THEN** 匹配到「天气」插件，且全程无网络请求

#### Scenario: 关键字搜索
- **WHEN** 用户输入「weather」
- **THEN** 匹配名称/描述/标签/ID 中含该词的插件

#### Scenario: 无结果
- **WHEN** 搜索词无任何匹配
- **THEN** 显示空结果提示，不清空分类栏

### Requirement: 分类与推荐
「发现」视图 SHALL 聚合「官方推荐」（索引标记为官方/推荐的插件）与「最近更新」（按更新时间倒序）。分类过滤 MUST 依据索引的 `category`/`tags` 映射到画板六分类；映射缺失的插件归入「工具」兜底，不丢失。

#### Scenario: 官方推荐
- **WHEN** 索引中某插件标记为官方
- **THEN** 出现在「发现」视图的官方推荐卡片区

#### Scenario: 最近更新排序
- **WHEN** 多个插件有不同更新时间
- **THEN** 「最近更新」列表按时间倒序展示，最新在前

#### Scenario: 分类兜底
- **WHEN** 某插件索引未提供可识别分类
- **THEN** 归入「工具」分类，仍可被搜索到

### Requirement: 详情数据按需拉取
打开详情时插件 SHALL 按需从索引仓库（GitHub Raw，同镜像配置）拉取该插件的 `plugins/<id>/plugin.json` 与 `versions/*.json` 并缓存，用于展示简介、截图、关键字、权限、版本历史、最低宿主版本与包大小。已缓存且未过期时 MUST 复用，不重复拉取。

#### Scenario: 首次打开详情
- **WHEN** 用户首次打开某插件详情
- **THEN** 从索引仓库拉取其展示信息与版本记录并渲染，随后缓存

#### Scenario: 再次打开复用缓存
- **WHEN** 短时间内再次打开同一插件详情
- **THEN** 直接用缓存渲染，不产生重复网络请求