## 1. 清单

- [ ] 1.1 `internal/plugin/manifest`：结构体、JSON 解析、带路径的错误列表
- [ ] 1.2 字段校验：`id`、版本、`apiVersion`、`memoryMB`、`ui`、`namespace` 保留字
- [ ] 1.3 `i18n` 覆盖与语言回退
- [ ] 1.4 单元测试：合法与非法清单样例集

## 2. 包

- [ ] 2.1 `internal/plugin/pkg`：zip 解包、路径穿越防护、结构校验
- [ ] 2.2 安装、卸载（可选删数据）、插件目录与数据目录布局
- [ ] 2.3 侧载“未验证”标注与确认

## 3. 匹配

- [ ] 3.1 指令表快照与替换
- [ ] 3.2 `keyword` 匹配（前缀、拼音全拼、首字母）
- [ ] 3.3 `regex`、`over`、`files`、`img`、`window` 匹配与 `payload`
- [ ] 3.4 排序规则与稳定性测试
- [ ] 3.5 与 `core` 集成：未命中插件不加载 wasm 的断言测试
