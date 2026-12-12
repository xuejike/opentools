## ADDED Requirements

### Requirement: 独立分发形态
市场 SHALL 以官方签名的 `.otp` 包分发，收录进索引仓库（`plugins/com.opentools.marketplace/`），经安装目录由 `DirSource` 加载，来源为已安装插件（`OriginInstalled`）。市场 MUST NOT 内嵌进主程序（不走 go:embed/buildbuiltin 常规注册）；SHALL 可卸载、可独立于主程序版本更新。插件清单 MUST 声明 `apiVersion` 与最低宿主版本，加载时校验兼容。

#### Scenario: 安装目录加载
- **WHEN** 市场 `.otp` 安装到插件目录后启动应用
- **THEN** 经 DirSource 扫描加载，与第三方插件同一条路径，关键字可搜索

#### Scenario: 可卸载
- **WHEN** 用户在插件管理或市场中卸载市场插件
- **THEN** 实例停止、包与关键字移除，主程序与其他插件不受影响

#### Scenario: 独立迭代
- **WHEN** 索引收录了市场新版本且宿主版本满足其最低要求
- **THEN** 市场可更新到新版本，无需升级主程序

### Requirement: 官方签名特权规则
宿主 SHALL 允许经内置官方公钥验签通过的已安装插件声明特权权限，并按内置同等待遇自动授予（授予者 system）、特权权限锁定不可撤销。信任判定 MUST 同时满足 keyID 匹配官方公钥与 ed25519 验签通过；验签结果与 keyID 元数据 MUST 由宿主安装管线/加载校验写入，插件不可自报。非官方签名（未签名、第三方签名、验签失败）的插件声明特权权限 MUST 在登记时被拒绝。

#### Scenario: 官方签名市场获得特权
- **WHEN** 官方签名的市场插件首次加载
- **THEN** `host.plugins.manage`、`host.settings` 自动授予，特权权限标记锁定

#### Scenario: 伪造 keyID 被拒
- **WHEN** 某包声称官方 keyID 但签名无法用官方公钥验证
- **THEN** 按第三方对待，声明特权权限被拒绝，不运行其代码

#### Scenario: 第三方签名被拒
- **WHEN** 非官方密钥签名的插件清单声明 `host.plugins.manage`
- **THEN** 登记被拒绝，不进入授权对话框

### Requirement: 预装与首次落位
应用分发 SHALL 携带官方签名的市场 `.otp` 预装包（资源文件，非内嵌字节）。首次启动时宿主 MUST 验签并校验哈希后落位安装目录并自动授予权限，全程 SHALL 可离线完成；已安装时 MUST 跳过。预装包验签失败 MUST 拒绝落位并提示从索引安装。

#### Scenario: 离线首次启动
- **WHEN** 全新安装且无网络
- **THEN** 预装市场包验签后落位，市场可打开（浏览显示空态/重试），不阻塞主程序

#### Scenario: 已安装跳过
- **WHEN** 安装目录已有市场插件（含更新后的版本）
- **THEN** 首次落位逻辑跳过，不用旧预装包覆盖新版本

#### Scenario: 预装包被篡改
- **WHEN** 预装包哈希或签名校验失败
- **THEN** 拒绝落位并提示从索引安装官方市场

### Requirement: 宿主引导入口
市场未安装时，宿主 SHALL 注册引导关键字（插件市场/市场/marketplace/market）；触发 SHALL 经 `host.plugins.install` 安装官方市场插件（优先本地预装包，无则从索引下载）并经宿主确认，完成后打开市场。市场已安装时 SHALL 由插件清单关键字接管，引导 MUST NOT 重复登记。引导逻辑 MUST 位于宿主，不依赖市场实例。

#### Scenario: 卸载后重新唤起
- **WHEN** 市场被卸载后用户输入「插件市场」并回车
- **THEN** 宿主触发官方市场安装（含确认），完成后打开市场浏览视图

#### Scenario: 离线重装
- **WHEN** 市场被卸载、网络不可用且本地预装包存在
- **THEN** 用预装包完成安装，不依赖网络

#### Scenario: 已安装不重复登记
- **WHEN** 市场已安装且正常运行
- **THEN** 关键字来自插件清单，宿主引导不重复登记同 ID 关键字

### Requirement: 市场自更新
`host.plugins.update` SHALL 支持市场自身 ID：宿主停止市场实例 → 原子替换包 → 热重载新实例。管线 MUST 在宿主 context 执行，实例被停 MUST NOT 中断安装；失败 MUST 回滚到上一版本并重载。市场重载后 SHALL 从私有库缓存与宿主查询恢复界面状态。

#### Scenario: 界面内自更新
- **WHEN** 市场自身出现在「可更新」列表且用户点击更新
- **THEN** 宿主完成停实例→替换→重载，市场以新版本重新打开，缓存数据不丢失

#### Scenario: 自更新失败回滚
- **WHEN** 新版本包校验失败或落位失败
- **THEN** 回滚到上一版本并重载，市场可继续使用

#### Scenario: 静默自更新
- **WHEN** 市场新版本无新增权限且静默更新开启
- **THEN** 后台完成自更新，下次打开即为新版本，不弹对话框