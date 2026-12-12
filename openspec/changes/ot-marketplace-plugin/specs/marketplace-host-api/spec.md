## ADDED Requirements

### Requirement: 特权方法与权限
宿主 SHALL 在 `host.plugins.*` 命名空间下扩展安装/更新类方法，全部要求**现有**特权权限 `host.plugins.manage`，MUST NOT 新增权限。该权限为特权、锁定（用户不可撤销）；仅内置插件或经官方公钥验签通过的已安装插件可声明（规则见 `marketplace-standalone`），非官方签名的第三方清单声明它 MUST 在登记时被拒绝。官方签名的市场插件首次加载时 SHALL 自动授予。新增方法集至少包含：`install`、`update`、`updateAll`、`rollback`、`updates`、`revoked`、`refreshIndex`。

#### Scenario: 第三方声明被拒
- **WHEN** 非官方签名的第三方插件清单声明 `host.plugins.manage`
- **THEN** 登记被拒绝，不进入授权对话框

#### Scenario: 官方签名市场自动授予
- **WHEN** 官方签名的市场插件（已安装来源）首次加载
- **THEN** `host.plugins.manage` 以系统授予写入权限存储，且标记锁定不可撤销

#### Scenario: 缺权限调用
- **WHEN** 未获该权限的实例调用 `host.plugins.install`
- **THEN** 返回 `permission_denied`，错误体带 `required` 字段

### Requirement: 安装管线
`host.plugins.install` SHALL 只接收 `{id, version?}`，由宿主用权威索引解析版本记录，MUST NOT 信任调用方传入的 URL 或哈希。下载 URL 取自索引版本记录（开发者自行托管，通常为 GitHub Release 附件）。管线 MUST 依次：下载 `.otp` → 校验 SHA-256 与大小 → 校验 ed25519 签名（官方用内置公钥，第三方用索引 `publisher.json` 公钥）→ 宿主绘制权限确认对话框 → 原子安装。任一步失败 MUST 回滚，不留半安装状态。安装成功 SHALL 保留上一版本（若存在）用于回退。

#### Scenario: 干净安装
- **WHEN** 调用 install 且包哈希、签名均通过，用户在宿主对话框同意
- **THEN** 插件落位安装目录并可加载，返回安装版本

#### Scenario: 哈希不符
- **WHEN** 下载包的 SHA-256 与索引记录不一致
- **THEN** 拒绝安装并回滚，返回校验失败错误，不弹确认对话框

#### Scenario: 签名不符
- **WHEN** 包签名无法用登记公钥验证
- **THEN** 拒绝安装并回滚，返回签名错误

#### Scenario: 下载中断
- **WHEN** 下载到一半网络断开
- **THEN** 清理临时文件，不留下半安装状态，返回可重试错误

#### Scenario: 权威解析
- **WHEN** 调用方试图传入自定义 URL 或哈希
- **THEN** 宿主忽略之，仍以自身索引解析的版本记录为准

### Requirement: 安装管线的宿主上下文
安装管线 MUST 在宿主自身的 context 中执行，不随调用方 wasm 实例的超时或崩溃而中断。安装 SHALL 原子（临时目录解包校验后改名落位）。调用方超时或崩溃时管线照常完成，结果可经 `host.plugins.list` / `host.plugins.updates` 恢复。

#### Scenario: 调用方崩溃
- **WHEN** 安装进行中市场插件实例崩溃
- **THEN** 宿主继续完成原子安装，重载插件后能查到已安装状态

#### Scenario: 调用方超时
- **WHEN** 插件等待超过其 timeoutSec
- **THEN** 宿主不被中断，安装要么成功落位要么回滚，无中间态

### Requirement: 更新与权限差异
`host.plugins.updates` SHALL 返回待更新列表，每项含当前版本、新版本与权限差异（新增/移除）。更新 SHALL 区分：无新增权限且静默开关开启时可静默更新；有新增权限 MUST 经宿主确认对话框列出差异并征得同意。`updateAll` MUST 跳过需要确认的项，只静默更新无新增权限者。

#### Scenario: 静默更新
- **WHEN** 新版本权限不变且静默更新开启
- **THEN** 宿主直接更新，不弹对话框

#### Scenario: 新增权限需确认
- **WHEN** 新版本新增了权限
- **THEN** 弹出宿主确认对话框列出新增权限，用户同意后才更新

#### Scenario: 全部更新跳过需确认项
- **WHEN** 调用 updateAll 且部分插件有新增权限
- **THEN** 只静默更新无新增权限的插件，需确认项保留在待更新列表

### Requirement: 回退
`host.plugins.rollback` SHALL 恢复上一版本包及其数据。无上一版本时 MUST 返回明确错误。回退后 SHALL 更新安装记录并触发热加载。

#### Scenario: 一键回退
- **WHEN** 更新后调用 rollback 且存在上一版本
- **THEN** 恢复上一版本及其数据，界面版本信息更新

#### Scenario: 无可回退版本
- **WHEN** 对从未更新过的插件调用 rollback
- **THEN** 返回「无上一版本」错误，不改动现状

### Requirement: 撤下处理
宿主 SHALL 依据索引 `revoked` 列表处理撤下：命中已安装插件 MUST 禁用其实例并通知；命中待安装版本 MUST 拒绝安装并说明原因。`host.plugins.revoked` SHALL 暴露撤下状态供界面展示。

#### Scenario: 已安装被撤下
- **WHEN** 刷新后发现某已安装插件被撤下
- **THEN** 宿主禁用其实例，市场界面显示撤下原因

#### Scenario: 拒绝安装撤下版本
- **WHEN** 尝试安装一个已被撤下的版本
- **THEN** 拒绝安装并返回撤下原因

### Requirement: 安装后热加载
安装/卸载/更新/回退成功后，宿主 MUST 重新扫描安装目录：装配新包实例、停止被卸载/禁用实例、增量刷新关键字索引，全程不重启应用。已安装 `.otp` 加载时 MUST 校验签名与哈希，验签结果与 keyID SHALL 写入包元数据供特权信任判定使用；未签名/未收录标注「未验证」。

#### Scenario: 安装即可搜索
- **WHEN** 安装成功后不重启应用
- **THEN** 新插件实例被加载，其关键字进入启动器索引可被搜索

#### Scenario: 卸载即移除
- **WHEN** 卸载成功后
- **THEN** 实例停止，关键字从索引移除，安装目录清理

#### Scenario: 加载时校验签名
- **WHEN** 加载一个签名无效的已安装 `.otp`
- **THEN** 拒绝加载并标注未验证/错误，不运行其代码

### Requirement: 客户端库补全与共用
`plugins/marketplace` 客户端库 SHALL 补全真实实现：远程索引拉取（ETag/镜像/间隔）、`.otp` 下载与校验、安装记录/备份/回退目标落盘、权限差异真实对比。宿主 `internal/market` 与 `otp install/uninstall/rollback` MUST 共用同一实现，行为一致。该库 MUST NOT import `internal/*`。

#### Scenario: 安装记录持久化
- **WHEN** 安装后重启应用
- **THEN** 安装记录与可回退版本从磁盘恢复，不丢失

#### Scenario: 命令行与宿主一致
- **WHEN** 分别用 otp 与宿主安装同一插件
- **THEN** 走同一下载/校验/落位逻辑，结果一致

#### Scenario: 无 internal 依赖
- **WHEN** 对客户端库执行依赖检查
- **THEN** 依赖图中不出现 `opentools/internal/`