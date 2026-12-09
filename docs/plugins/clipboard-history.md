# 官方插件：clipboard-history（剪贴板历史）

移植自 [openDitto](https://github.com/xuejike/openditto) 的行为，作为**后台 wasm 插件 + DSL 界面**实现，是 openTools 插件体系的第一个压力测试。里程碑：M3。

## 目标功能（对应 openDitto）

- 后台记录文本、HTML、图片、文件列表，保留多格式原始数据，粘贴时完整还原。
- 全局快捷键呼出历史面板；回车粘贴，`Ctrl+Enter` 纯文本粘贴；`Shift+↑/↓` 多选合并粘贴。
- 搜索：子串、全拼（`nihao`）、首字母（`nh`）、`#tag` 过滤。
- 固定（pin）、标签、删除、按容量自动清理。
- 忽略规则：大小写不敏感的子串规则，命中内容不记录；跳过密码管理器的保密内容（宿主已过滤 `concealed`）。
- 快速粘贴：`Ctrl+Alt+1..9/0` 直接粘贴前 10 项。

## 清单

```json
{
  "id": "dev.opentools.clipboard-history",
  "name": "剪贴板历史",
  "version": "0.1.0",
  "apiVersion": 1,
  "main": "plugin.wasm",
  "memoryMB": 32,
  "background": { "events": ["clipboard.change", "window.hidden"] },
  "permissions": ["db", "clipboard.read", "clipboard.write", "clipboard.watch", "shortcut", "input.paste", "window"],
  "features": [{ "code": "history", "explain": "剪贴板历史", "cmds": ["cb", "jtb", "clipboard"] }],
  "ui": { "mode": "dsl", "templates": ["ui/panel.mgv", "ui/settings.mgv"], "view": "panel",
          "state": ["query", "items", "selected", "tagFilter"],
          "actions": ["paste", "pastePlain", "pin", "delete", "addTag", "quickPaste"] }
}
```

不申请 `net`，也不申请 `fs`：图片等大对象存放在插件私有数据目录（无需授权）。

## 架构

```
宿主                         插件（wasm，常驻 ≤ 32 MB）
clipboard.change（摘要）──▶  OnEvent → 忽略规则 → 按需 readText/readImage → 写 SQLite
全局快捷键 ot.shortcut ───▶  OnEvent(shortcut) → ot.window.show("panel") → 载入前 N 项
面板输入 v-model(query) ──▶  OnChange → 搜索（SQL + ot.text）→ state_set(items)
@click paste ─────────────▶  OnAction → ot.clipboard.writeFormats → ot.system.paste
```

模块划分：`logic/store`（SQLite）、`logic/search`（拼音、tag 解析）、`logic/ignore`、`logic/capture`、`main.go`（事件绑定）。逻辑层不依赖 `ot`，可原生测试，openDitto 现有 `internal/core` 的测试可大部分直接迁移。

## 数据模型（插件私有 SQLite）

```sql
CREATE TABLE clip (
  id        INTEGER PRIMARY KEY,
  created   INTEGER NOT NULL,
  kind      TEXT NOT NULL,          -- text / html / image / files
  preview   TEXT NOT NULL,          -- 展示用摘要（≤ 200 字符）
  search    TEXT NOT NULL,          -- 小写全文（截断到 4 KB）用于子串
  pinyin    TEXT NOT NULL,          -- 全拼 + 首字母，写入时由 ot.text.pinyin 计算
  pinned    INTEGER NOT NULL DEFAULT 0,
  source    TEXT,                   -- 来源应用
  size      INTEGER NOT NULL
);
CREATE TABLE clip_data (            -- 多格式原始数据
  clip_id   INTEGER NOT NULL REFERENCES clip(id) ON DELETE CASCADE,
  format    TEXT NOT NULL,
  inline    BLOB,                   -- ≤ 64 KB 直接内联
  path      TEXT,                   -- 更大的内容落到私有目录文件
  PRIMARY KEY (clip_id, format)
);
CREATE TABLE tag (clip_id INTEGER NOT NULL, name TEXT NOT NULL, PRIMARY KEY (clip_id, name));
CREATE INDEX clip_created ON clip(created DESC);
CREATE TABLE kv (k TEXT PRIMARY KEY, v TEXT);  -- 设置：容量、忽略规则、快捷键、语言
```

去重：写入前按内容哈希查最近记录，命中则只更新 `created`。容量清理：超过上限时删除最旧的非固定项及其文件，在空闲时批量执行。

## 同步

默认**不参与**同步（内容敏感且体积大）。用户可在

| 风险 | 措施 |
|---|---|
| 大图片/大文本占 wasm 内存 | 事件只带摘要；图片由宿主落盘返回路径，插件不读入线性内存，只记录路径；文本只读入前 4 KB 做搜索 |
| 常驻内存 | 不缓存历史，面板显示时只查询前 50 项；搜索结果同样分页 |
| CPU | 无轮询；仅事件触发；搜索走 SQLite 索引 |
| 粘贴还原 | `ot.clipboard.writeFormats` 由宿主一次写入多格式，避免 wasm 搬运大数据 |

## 界面（`.mgv`）

面板与 openDitto 一致：搜索框 + 虚拟化列表 + 页脚。要点：

```html
<template name="panel">
  <column fill>
    <row padding="16 18" gap="12" align="center">
      <icon src="./icons/search.svg" size="20" :color="theme.textMuted" />
      <text-input v-model="query" grow="1" font-size="20" :placeholder="t('cb.search')" @submit="paste" />
    </row>
    <divider />
    <list source="items" grow="1" padding="6" v-model="selected">
      <item>
        <row padding="6 10" gap="12" align="center" radius="8" :background="item.rowBg">
          <text font-size="11" width="12">{{ item.badge }}</text>
          <thumbnail v-if="item.thumb" :handle="item.thumb" size="34" />
          <text single-line>{{ item.preview }}</text>
        </row>
      </item>
      <empty><text :color="theme.textMuted" padding="16">{{ emptyText }}</text></empty>
    </list>
  </column>
</template>
```

- 行背景（选中高亮）、序号徽标、预览文本由插件在 `state_set` 时算好（`rowBg` 使用宿主定义的主题 token 名，如 `"accent"`，由模板映射）。
- 快捷键（`Shift+↑/↓`、`Ctrl+P`、`Ctrl+T`、`Del`）在模板的 `<shortcuts>` 里声明并映射到动作；快速粘贴的全局快捷键用 `ot.shortcut` 注册。
- 设置页（容量、忽略规则、快捷键、语言）用 `tabs` + 插件自带的 `<cb:recorder>` 组件（基于原语 `key-capture`，约 40 行）。

## 对宿主与 mygo-dsl 的依赖

| 依赖 | 来源 |
|---|---|
| `clipboard.change` 事件、`ot.clipboard.writeFormats`、`readImage` 落盘 | 宿主 M3 |
| `ot.shortcut`、`ot.system.paste`（含还原剪贴板选项）、`ot.app.foreground` | 宿主 M3 |
| `ot.text.pinyin` / `match` | 宿主 M3 |
| 原语 `key-capture`、`image :handle`、`<shortcuts>` 块 | mygo-dsl + 宿主原语 |
| 呼出面板显示在光标所在显示器、失焦隐藏 | 宿主 `ot.window.show`（复用启动器面板的行为） |

## 验收

- 功能与 openDitto 当前行为一致（以其 `ui.Tester` 用例对照迁移）。
- 空闲：后台实例 ≤ 32 MB，无 CPU 占用；记录一条文本 ≤ 5 ms；面板呼出到可见 ≤ 100 ms（含查询）。
- 权限界面：安装时清楚提示 `clipboard.watch`、`input.paste` 的含义。
- 关闭插件后，历史数据保留，重新启用可继续使用；卸载时询问是否删除数据。
