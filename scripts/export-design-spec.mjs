// 设计规格导出脚本：从 OpenPencil 设计稿导出归一化的布局与配色规格。
//
// 数据来源（均为 --file 模式，不依赖运行中的 OpenPencil 实例）：
//   op page list            页面列表
//   op get --page --depth   节点树（相对坐标、fill 颜色、字体、自动布局规则）
//   op layout --page        解析后的几何（用于位置交叉校验；fill_container 在其中为百分比 100）
//
// 用法：
//   node scripts/export-design-spec.mjs [--file docs/UI.op] [--out internal/uitest/testdata/design-spec.json]
//
// 输出 design-spec.json：按画板组织，坐标为画板相对值，fill_container 已解析为实际像素。
// 对同一份未变更的 .op 文件，输出内容确定一致（无时间戳、节点顺序稳定）。

import { spawnSync } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';

// ---------- CLI 参数 ----------

function parseArgs(argv) {
  const args = { file: 'docs/UI.op', out: 'internal/uitest/testdata/design-spec.json' };
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--file') args.file = argv[++i];
    else if (argv[i] === '--out') args.out = argv[++i];
    else if (argv[i] === '--help') {
      console.log('用法: node scripts/export-design-spec.mjs [--file <.op>] [--out <json>]');
      process.exit(0);
    } else {
      console.error(`未知参数: ${argv[i]}`);
      process.exit(1);
    }
  }
  return args;
}

// ---------- op CLI 调用 ----------

function op(args) {
  // Windows 下 op 为 .cmd 包装，需要 shell 解析
  const r = spawnSync('op', args, { shell: true, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
  if (r.status !== 0) {
    throw new Error(`op ${args.join(' ')} 失败: ${r.stderr || r.stdout}`);
  }
  try {
    return JSON.parse(r.stdout);
  } catch (e) {
    throw new Error(`op ${args.join(' ')} 输出不是合法 JSON: ${e.message}`);
  }
}

// ---------- 颜色归一化 ----------

// 将 #rgb / #rrggbb / #rrggbbaa 归一化为 { color: "#rrggbb", alpha: 0~1 }
function normalizeColor(raw) {
  if (typeof raw !== 'string') return null;
  let s = raw.trim().toLowerCase();
  if (!s.startsWith('#')) return null;
  s = s.slice(1);
  if (s.length === 3) s = s.split('').map((c) => c + c).join('');
  if (s.length === 4) s = s.split('').map((c) => c + c).join('');
  if (s.length !== 6 && s.length !== 8) return null;
  const color = '#' + s.slice(0, 6);
  const alpha = s.length === 8 ? parseInt(s.slice(6, 8), 16) / 255 : 1;
  return { color, alpha: Math.round(alpha * 1000) / 1000 };
}

// 提取首个 solid 填充色；非 solid（渐变等）记录类型但颜色为 null
function extractFill(fill) {
  if (!Array.isArray(fill) || fill.length === 0) return null;
  const f = fill[0];
  if (f.type !== 'solid') return { type: f.type, color: null, alpha: 1 };
  const c = normalizeColor(f.color);
  if (!c) return { type: 'solid', color: null, alpha: 1 };
  return { type: 'solid', color: c.color, alpha: c.alpha };
}

// ---------- padding 归一化 ----------

// padding 可能为：数字（四边）、[v, h]、[t, r, b, l]
function normalizePadding(p) {
  if (p == null) return [0, 0, 0, 0];
  if (typeof p === 'number') return [p, p, p, p];
  if (Array.isArray(p)) {
    if (p.length === 1) return [p[0], p[0], p[0], p[0]];
    if (p.length === 2) return [p[0], p[1], p[0], p[1]];
    if (p.length === 4) return [p[0], p[1], p[2], p[3]];
  }
  return [0, 0, 0, 0];
}

// ---------- fill_container 解析 ----------

const isFill = (v) => v === 'fill_container';
const isNum = (v) => typeof v === 'number' && Number.isFinite(v);

// 自顶向下解析 fill_container：先用已解析的父节点算出自身尺寸，再递归子节点。
// 主轴剩余空间 = 父内容盒 - 固定尺寸兄弟之和 - gap*(n-1)，多个 fill 兄弟均分；
// 交叉轴直接取父内容盒尺寸。
function resolveSizes(node, parent) {
  if (parent) {
    const pad = normalizePadding(parent.padding);
    const contentW = isNum(parent.width) ? parent.width - pad[1] - pad[3] : null;
    const contentH = isNum(parent.height) ? parent.height - pad[0] - pad[2] : null;
    const gap = isNum(parent.gap) ? parent.gap : 0;
    const mode = parent.layout; // horizontal | vertical | undefined(绝对布局)
    const siblings = Array.isArray(parent.children) ? parent.children : [];

    for (const axis of ['width', 'height']) {
      if (!isFill(node[axis])) continue;
      const content = axis === 'width' ? contentW : contentH;
      if (content == null) continue; // 父尺寸未解析时保留标记，由 warnings 暴露
      const isMain = (mode === 'horizontal' && axis === 'width') || (mode === 'vertical' && axis === 'height');
      let avail = content;
      if (isMain) {
        const fixed = siblings.filter((c) => !isFill(c[axis])).reduce((s, c) => s + (isNum(c[axis]) ? c[axis] : 0), 0);
        const fillCount = siblings.filter((c) => isFill(c[axis])).length;
        avail = (content - fixed - gap * (siblings.length - 1)) / Math.max(1, fillCount);
      }
      node[axis] = Math.round(Math.max(0, avail) * 100) / 100;
    }
  }
  if (Array.isArray(node.children)) for (const c of node.children) resolveSizes(c, node);
}

// ---------- 节点归一化 ----------

// 将 op get 节点转为规格节点：坐标累计为画板相对值，保留父相对值供布局比对。
function normalizeNode(raw, offsetX, offsetY, warnings, artboardName) {
  const x = isNum(raw.x) ? raw.x : 0;
  const y = isNum(raw.y) ? raw.y : 0;
  const absX = offsetX + x;
  const absY = offsetY + y;

  const node = {
    id: raw.id,
    name: raw.name ?? '',
    type: raw.type ?? 'frame',
    x: round2(absX),
    y: round2(absY),
    relX: round2(x),
    relY: round2(y),
    width: isNum(raw.width) ? round2(raw.width) : raw.width,
    height: isNum(raw.height) ? round2(raw.height) : raw.height,
  };

  // 配色与描边
  const fill = extractFill(raw.fill);
  if (fill) node.fill = fill;
  if (raw.stroke && Array.isArray(raw.stroke.fill)) {
    const sf = extractFill(raw.stroke.fill);
    if (sf) node.stroke = { color: sf.color, alpha: sf.alpha, thickness: raw.stroke.thickness ?? 1 };
  }
  if (isNum(raw.cornerRadius)) node.cornerRadius = raw.cornerRadius;
  if (isNum(raw.opacity)) node.opacity = raw.opacity;

  // 文本与字体
  if (raw.type === 'text') {
    node.content = raw.content ?? '';
    node.font = {
      family: raw.fontFamily ?? '',
      size: raw.fontSize ?? null,
      weight: raw.fontWeight ?? null,
      lineHeight: raw.lineHeight ?? null,
      align: raw.textAlign ?? 'left',
    };
  }

  // 自动布局规则
  if (raw.layout || raw.gap != null || raw.padding != null || raw.justifyContent || raw.alignItems) {
    node.autoLayout = {
      mode: raw.layout ?? 'none',
      gap: isNum(raw.gap) ? raw.gap : 0,
      padding: normalizePadding(raw.padding),
      justify: raw.justifyContent ?? 'start',
      align: raw.alignItems ?? 'start',
    };
  }

  // 未解析的尺寸标记
  for (const axis of ['width', 'height']) {
    if (typeof node[axis] === 'string') {
      warnings.push(`画板「${artboardName}」节点 ${raw.id}(${raw.name}) 的 ${axis} 未能解析: ${node[axis]}`);
    }
  }

  if (Array.isArray(raw.children)) {
    node.children = raw.children.map((c) => normalizeNode(c, absX, absY, warnings, artboardName));
  }
  return node;
}

const round2 = (v) => Math.round(v * 100) / 100;

// ---------- layout 交叉校验 ----------

// op layout 的坐标为画布绝对值；fill_container 尺寸在其中是百分比 100，不可用。
// 这里仅校验位置与数值尺寸，偏差 > 0.5px 记入 warnings。
function collectLayout(node, map) {
  map.set(node.id, node);
  if (Array.isArray(node.children)) for (const c of node.children) collectLayout(c, map);
}

function crossCheck(specNode, layoutMap, artboardX, artboardY, warnings, artboardName) {
  const l = layoutMap.get(specNode.id);
  if (l) {
    const lx = l.x - artboardX;
    const ly = l.y - artboardY;
    if (Math.abs(lx - specNode.x) > 0.5 || Math.abs(ly - specNode.y) > 0.5) {
      warnings.push(`画板「${artboardName}」节点 ${specNode.id} 位置与 op layout 不一致: spec(${specNode.x},${specNode.y}) layout(${lx},${ly})`);
    }
    for (const axis of ['width', 'height']) {
      if (isNum(specNode[axis]) && isNum(l[axis]) && l[axis] !== 100 && Math.abs(l[axis] - specNode[axis]) > 0.5) {
        warnings.push(`画板「${artboardName}」节点 ${specNode.id} 的 ${axis} 与 op layout 不一致: spec=${specNode[axis]} layout=${l[axis]}`);
      }
    }
  }
  if (specNode.children) for (const c of specNode.children) crossCheck(c, layoutMap, artboardX, artboardY, warnings, artboardName);
}

// ---------- 主题识别 ----------

function detectTheme(name) {
  if (/暗色|dark/i.test(name)) return 'dark';
  if (/亮色|light/i.test(name)) return 'light';
  return 'light'; // 未标注时默认亮色
}

// ---------- 主流程 ----------

function main() {
  const args = parseArgs(process.argv.slice(2));
  const file = args.file;
  const warnings = [];

  const { pages } = op(['page', 'list', '--file', file]);
  const artboards = [];

  for (const page of pages) {
    // 节点详情树（相对坐标 + 样式 + 布局规则）
    const { nodes } = op(['get', '--file', file, '--page', page.id, '--depth', '50']);
    // 解析后几何（交叉校验用）
    const { layout } = op(['layout', '--file', file, '--page', page.id, '--depth', '50']);
    const layoutMap = new Map();
    for (const ab of layout) collectLayout(ab, layoutMap);

    for (const raw of nodes) {
      // 画板自身：先解析 fill_container，再归一化坐标。
      // get 的子节点坐标为父相对值，画板自身的画布坐标即原点偏移，需减去。
      resolveSizes(raw, null);
      const spec = normalizeNode(raw, -(raw.x ?? 0), -(raw.y ?? 0), warnings, raw.name);
      crossCheck(spec, layoutMap, raw.x ?? 0, raw.y ?? 0, warnings, raw.name);

      artboards.push({
        id: raw.id,
        name: raw.name ?? '',
        pageId: page.id,
        page: page.name,
        interface: page.name, // 界面归属：页面名（如 "08 JSON 工具"）
        theme: detectTheme(raw.name ?? ''),
        width: spec.width,
        height: spec.height,
        root: spec,
      });
    }
  }

  const spec = { version: 1, source: file.replace(/\\/g, '/'), artboards };
  const out = resolve(args.out);
  mkdirSync(dirname(out), { recursive: true });
  writeFileSync(out, JSON.stringify(spec, null, 2) + '\n', 'utf8');

  console.log(`已导出 ${artboards.length} 个画板到 ${out}`);
  if (warnings.length) {
    console.warn(`警告 ${warnings.length} 条:`);
    for (const w of warnings) console.warn('  - ' + w);
  }
}

main();