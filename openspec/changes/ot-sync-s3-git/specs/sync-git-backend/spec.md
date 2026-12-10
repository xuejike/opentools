## ADDED Requirements

### Requirement: 一次同步流程
Git 后端 SHALL 按 `fetch`、应用他人新分段、提交自己目录下新文件、`push` 的顺序同步；`push` 被拒时 MUST 重新 `fetch`，把自己的文件放到新的远端提交之上再 `push`。

#### Scenario: 非快进
- **WHEN** 两设备同时 `push`，后者被拒
- **THEN** 后者 `fetch` 后重做 `push` 成功，无需合并冲突

### Requirement: 认证与存储
认证 SHALL 使用 HTTPS 加私人令牌，令牌存系统凭据库；本地使用浅克隆（depth 1）；go-git MUST 只在同步期间加载，用后释放。

#### Scenario: 同步结束
- **WHEN** 一次同步完成
- **THEN** 仓库句柄释放，不常驻内存

### Requirement: Gitee 预设
预设 SHALL 提供地址模板 `https://gitee.com/<user>/<repo>.git` 与创建私人令牌的说明，并建议使用专用私有仓库。

#### Scenario: 预设
- **WHEN** 选择 Gitee 预设
- **THEN** 表单预填地址模板与说明

### Requirement: 历史膨胀提示
当仓库提交数或体积超过阈值（默认 200 提交或约 50 MB）时，宿主 SHALL 提示用户整理历史或新建仓库；首版 MUST NOT 自动重写历史。

#### Scenario: 超阈值
- **WHEN** 提交数达到 200
- **THEN** 状态页显示提示，不自动修改远端历史
