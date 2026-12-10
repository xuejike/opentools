## 1. 签名与校验

- [ ] 1.1 `otp sign` 与密钥管理（`otp keygen`）
- [ ] 1.2 宿主校验：签名、哈希、ID 与公钥绑定、换钥规则
- [ ] 1.3 “未验证”标注与官方公钥内置

## 2. 索引仓库

- [ ] 2.1 创建 `xuejike/opentools-index`，结构与 Schema
- [ ] 2.2 `validate.yml`：哈希、签名、清单一致、权限差异标签、禁止组合
- [ ] 2.3 `revoked` 列表格式

## 3. 客户端

- [ ] 3.1 索引拉取（ETag、间隔、镜像）与本地搜索
- [ ] 3.2 安装流程与回滚
- [ ] 3.3 后台更新、静默更新开关、权限变化确认
- [ ] 3.4 上一版本保留与一键回退
- [ ] 3.5 撤下处理

## 4. CLI

- [ ] 4.1 `otp publish`（生成 PR）
- [ ] 4.2 `otp install`
- [ ] 4.3 `otp verify`（干净安装、升级、压力、报告）

## 5. 组件源码包

- [ ] 5.1 `otp add ui/...` 与 `@opentools/ui` 初版组件（`key-recorder`、`thumbnail-grid`、`code-view`、`tree-view`）

## 6. UI 对照

- [ ] 6.1 对照 `UI.fig` 的上述画板实现界面，逐画板截图与设计稿比对（含亮暗主题）
