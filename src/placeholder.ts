import type { FieldType, Issue, PlaceholderMatch, TypeInfo } from './types.ts';

export const TYPE_INFOS: TypeInfo[] = [
  {
    id: 'string',
    name: '字符串',
    aliases: ['文本', '单行文本', 'string', 'text', 'str'],
    control: 'input',
    large: false,
    description: '单行文本，原位替换。',
    example: '示例文本',
  },
  {
    id: 'paragraph',
    name: '段落',
    aliases: ['多行文本', '长文本', 'textarea', 'paragraph'],
    control: 'textarea',
    large: true,
    description: '多行纯文本，按换行拆分为段落/换行。',
    example: '第一段\n第二段',
  },
  {
    id: 'richtext',
    name: '富文本',
    aliases: ['复杂段落', 'richtext', 'rich', 'html'],
    control: 'richtext',
    large: true,
    description: '带格式段落，支持加粗/斜体/下划线/颜色/链接/列表。',
    example: '<p>带 <b>格式</b> 的段落</p>',
  },
  {
    id: 'number',
    name: '数字',
    aliases: ['number', 'num'],
    control: 'number',
    large: false,
    description: '数值，可按千分位/小数位格式化。',
    example: 123,
  },
  {
    id: 'date',
    name: '日期',
    aliases: ['date', '年月日'],
    control: 'date',
    large: false,
    description: '日期，默认输出 YYYY年M月D日。',
    example: '2026-12-05',
  },
  {
    id: 'select',
    name: '单选',
    aliases: ['select', '枚举', 'enum', 'choice'],
    control: 'select',
    large: false,
    description: '从预设选项中选择一个。',
    example: '选项A',
  },
  {
    id: 'multiselect',
    name: '多选',
    aliases: ['multiselect', 'multi'],
    control: 'multiselect',
    large: false,
    description: '从预设选项中选择多个，按分隔符写入。',
    example: ['选项A', '选项B'],
  },
  {
    id: 'bool',
    name: '布尔',
    aliases: ['checkbox', 'bool', '是否'],
    control: 'checkbox',
    large: false,
    description: '是/否，默认写入“是/否”。',
    example: true,
  },
  {
    id: 'list',
    name: '列表',
    aliases: ['list', '条目'],
    control: 'list',
    large: true,
    description: '多条条目，继承模板列表样式逐条生成。',
    example: ['条目一', '条目二'],
  },
  {
    id: 'table',
    name: '表格',
    aliases: ['table'],
    control: 'table',
    large: true,
    description: '表格数据，填充模板表格或按配置生成。',
    example: { columns: ['名称', '数量'], rows: [['示例', '1']] },
  },
  {
    id: 'image',
    name: '图片',
    aliases: ['image', 'img', '照片'],
    control: 'image',
    large: true,
    description: '图片附件，内联插入并等比缩放。',
    example: { fileId: 'img_xxx' },
  },
  {
    id: 'heading',
    name: '标题',
    aliases: ['heading', 'title'],
    control: 'heading',
    large: false,
    description: '写入标题段落，保留原有标题样式。',
    example: '一级标题',
  },
];

const normalizeTypeToken = (s: string): string => s.trim().toLowerCase().replace(/\s+/g, '');

const aliasIndex = new Map<string, FieldType>();
const infoByType = new Map<FieldType, TypeInfo>();

for (const info of TYPE_INFOS) {
  infoByType.set(info.id, info);
  aliasIndex.set(normalizeTypeToken(info.name), info.id);
  aliasIndex.set(normalizeTypeToken(info.id), info.id);
  for (const alias of info.aliases) aliasIndex.set(normalizeTypeToken(alias), info.id);
}

export function lookupType(token: string): FieldType | null {
  return aliasIndex.get(normalizeTypeToken(token)) ?? null;
}

export function typeInfo(type: FieldType): TypeInfo {
  return infoByType.get(type) ?? TYPE_INFOS[0];
}

export function displayType(type: FieldType): string {
  return typeInfo(type).name;
}

export function allTypes(): TypeInfo[] {
  return TYPE_INFOS.map((t) => ({ ...t, aliases: [...t.aliases] }));
}

/** 字段去重键：折叠空白、忽略大小写。 */
export function normalizeKey(name: string): string {
  return name.trim().replace(/\s+/g, ' ').toLowerCase();
}

function levenshtein(a: string, b: string): number {
  const ar = Array.from(a);
  const br = Array.from(b);
  if (!ar.length) return br.length;
  if (!br.length) return ar.length;
  let prev = Array.from({ length: br.length + 1 }, (_, i) => i);
  let cur = new Array<number>(br.length + 1);
  for (let i = 1; i <= ar.length; i++) {
    cur[0] = i;
    for (let j = 1; j <= br.length; j++) {
      const cost = ar[i - 1] === br[j - 1] ? 0 : 1;
      cur[j] = Math.min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + cost);
    }
    [prev, cur] = [cur, prev];
  }
  return prev[br.length];
}

export function suggestType(token: string): { type: FieldType; distance: number } | null {
  const normalized = normalizeTypeToken(token);
  if (Array.from(normalized).length < 2) return null;
  let best: { type: FieldType; distance: number } | null = null;
  for (const [alias, type] of aliasIndex) {
    const distance = levenshtein(normalized, alias);
    if (!best || distance < best.distance) best = { type, distance };
  }
  if (!best || best.distance > 2) return null;
  return best;
}

/**
 * 解析 {{ }} 内部文本。
 *
 * 1. 取最后一个冒号切分；
 * 2. 右侧命中类型词表 -> 类型；右侧为空 -> 忽略冒号；
 * 3. 右侧与已知类型编辑距离为 1 -> 按该类型处理并告警；
 * 4. 其余情况整段都是字段名（允许字段名里带冒号）。
 */
export function parsePlaceholder(content: string): {
  name: string;
  type: FieldType;
  typeExplicit: boolean;
  issues: Issue[];
} {
  const trimmed = content.trim();
  if (!trimmed) {
    return { name: '', type: 'string', typeExplicit: false, issues: [{ code: 'EMPTY_PLACEHOLDER', message: '占位符内容为空，已忽略' }] };
  }

  const colon = Math.max(trimmed.lastIndexOf(':'), trimmed.lastIndexOf('：'));
  if (colon < 0) return { name: trimmed, type: 'string', typeExplicit: false, issues: [] };

  const name = trimmed.slice(0, colon).trim();
  const suffix = trimmed.slice(colon + 1).trim();

  if (!suffix) {
    if (!name) return { name: '', type: 'string', typeExplicit: false, issues: [{ code: 'EMPTY_NAME', message: '字段名为空，已忽略' }] };
    return { name, type: 'string', typeExplicit: false, issues: [] };
  }

  const exact = lookupType(suffix);
  if (exact) {
    if (!name) return { name: '', type: 'string', typeExplicit: false, issues: [{ code: 'EMPTY_NAME', message: '字段名为空，已忽略' }] };
    return { name, type: exact, typeExplicit: true, issues: [] };
  }

  const suggestion = suggestType(suffix);
  if (suggestion) {
    if (suggestion.distance === 1 && name) {
      return {
        name,
        type: suggestion.type,
        typeExplicit: true,
        issues: [
          {
            code: 'TYPE_TYPO',
            message: `类型「${suffix}」疑似拼写错误，已按「${displayType(suggestion.type)}」处理`,
            suggest: suggestion.type,
          },
        ],
      };
    }
    return {
      name: trimmed,
      type: 'string',
      typeExplicit: false,
      issues: [
        {
          code: 'TYPE_UNKNOWN',
          message: `类型「${suffix}」未识别，已把整段作为字段名；是否想用「${displayType(suggestion.type)}」？`,
          suggest: suggestion.type,
        },
      ],
    };
  }

  return { name: trimmed, type: 'string', typeExplicit: false, issues: [] };
}

const PLACEHOLDER_RE = /\{\{([^{}\n]+?)\}\}/g;
const EMPTY_RE = /\{\{\s*\}\}/g;

/** 在纯文本中查找占位符（按出现顺序）。 */
export function findPlaceholders(text: string): PlaceholderMatch[] {
  const out: PlaceholderMatch[] = [];
  const occupied: Array<[number, number]> = [];

  PLACEHOLDER_RE.lastIndex = 0;
  let m: RegExpExecArray | null;
  while ((m = PLACEHOLDER_RE.exec(text))) {
    const start = m.index;
    const end = start + m[0].length;
    const parsed = parsePlaceholder(m[1]);
    out.push({
      start,
      end,
      raw: m[0],
      name: parsed.name,
      type: parsed.type,
      typeExplicit: parsed.typeExplicit,
      issues: parsed.issues,
    });
    occupied.push([start, end]);
  }

  EMPTY_RE.lastIndex = 0;
  while ((m = EMPTY_RE.exec(text))) {
    const start = m.index;
    const end = start + m[0].length;
    if (occupied.some(([s, e]) => start >= s && start < e)) continue;
    out.push({
      start,
      end,
      raw: m[0],
      name: '',
      type: 'string',
      typeExplicit: false,
      issues: [{ code: 'EMPTY_PLACEHOLDER', message: '占位符内容为空，已忽略' }],
    });
  }

  return out.sort((a, b) => a.start - b.start);
}
