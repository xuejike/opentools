## ADDED Requirements

### Requirement: Remote 接口
后端 SHALL 实现 `Put`、`Get`、`List`、`Delete`、`Probe`；引擎 MUST NOT 使用条件写、锁、强 ETag 或多段上传。

#### Scenario: 更换后端
- **WHEN** 用内存后端替换 WebDAV 后端运行同一测试集
- **THEN** 引擎测试结果相同

### Requirement: WebDAV 实现
WebDAV 后端 SHALL 用标准库 `net/http` 实现 `PROPFIND`、`GET`、`PUT`、`DELETE`、`MKCOL`；根目录下建可写子目录（默认 `/openTools/`），首次逐级 `MKCOL`。

#### Scenario: 首次连接
- **WHEN** 目标子目录不存在
- **THEN** 后端逐级创建后再写入

### Requirement: 坚果云兼容
坚果云预设 SHALL 使用 `https://dav.jianguoyun.com/dav/`，不使用 `LOCK` 与 `If-Match`；`PUT` 后短暂不可见时 MUST 小幅重试；遇到 429 或限流响应 MUST 按 `Retry-After` 退避。

#### Scenario: 限流
- **WHEN** 服务器返回 429 与 `Retry-After: 60`
- **THEN** 60 s 内不再请求

### Requirement: 测试连接
`Probe` SHALL 写、读、列、删一个临时对象并返回具体失败项。

#### Scenario: 权限不足
- **WHEN** 目录只读，写失败
- **THEN** 结果指出“写入失败”，其余项照常报告
