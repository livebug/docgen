import { findPlaceholders, normalizeKey, typeInfo } from '../placeholder.ts';
import type { Field, FieldType, Occurrence, ScanResult, ScanWarning } from '../types.ts';
import { paragraphText } from './text.ts';
import { openDocx, textParts, type DocxPackage } from './zip.ts';
import { attr, child, children, parseXml } from './xml.ts';
import type { Element } from '@xmldom/xmldom';

export interface ParaRef {
  element: Element;
  index: number;
  tablePath: number[];
  heading: number;
}

const headingLevel = (p: Element): number => {
  const pPr = child(p, 'pPr');
  if (!pPr) return 0;

  const outline = child(pPr, 'outlineLvl');
  if (outline) {
    const value = attr(outline, 'val');
    const n = value === null ? NaN : Number(value);
    if (Number.isInteger(n) && n >= 0 && n <= 8) return n + 1;
  }

  const style = child(pPr, 'pStyle');
  if (!style) return 0;
  const raw = attr(style, 'val');
  if (!raw) return 0;
  const value = raw.toLowerCase().replace(/\s+/g, '');
  for (const prefix of ['heading', '标题']) {
    if (!value.startsWith(prefix)) continue;
    const n = Number(value.slice(prefix.length));
    if (Number.isInteger(n) && n >= 1 && n <= 9) return n;
  }
  return 0;
};

export const collectParagraphs = (root: Element): ParaRef[] => {
  const out: ParaRef[] = [];

  const walk = (node: Element, tablePath: number[]) => {
    let tableIndex = 0;
    for (const el of children(node)) {
      switch (el.localName) {
        case 'txbxContent':
          // 文本框内容 v1 暂不扫描，避免与正文重复。
          break;
        case 'p':
          out.push({ element: el, index: out.length, tablePath: [...tablePath], heading: headingLevel(el) });
          break;
        case 'tbl': {
          const index = tableIndex++;
          children(el, 'tr').forEach((tr, row) => {
            children(tr, 'tc').forEach((tc, cell) => {
              walk(tc, [...tablePath, index, row, cell]);
            });
          });
          break;
        }
        default:
          walk(el, tablePath);
      }
    }
  };

  walk(root, []);
  return out;
};

const snippet = (text: string, max = 120): string => {
  const value = text.trim();
  return value.length <= max ? value : `${value.slice(0, max)}…`;
};

export function scanPackage(pkg: DocxPackage, file?: string): ScanResult {
  const result: ScanResult = { file, fields: [], warnings: [], parts: textParts(pkg), placeholders: 0 };
  const index = new Map<string, Field>();
  const explicitKeys = new Set<string>();

  const warn = (warning: ScanWarning) => result.warnings.push(warning);

  const setType = (field: Field, type: FieldType) => {
    const info = typeInfo(type);
    field.type = type;
    field.typeName = info.name;
    field.control = info.control;
  };

  for (const part of result.parts) {
    let doc;
    try {
      doc = parseXml(pkg.files[part], part);
    } catch (err) {
      warn({
        code: 'PART_PARSE_ERROR',
        message: err instanceof Error ? err.message : String(err),
        part,
        paragraph: -1,
      });
      continue;
    }

    const root = doc.documentElement;
    if (!root) continue;
    const paras = collectParagraphs(root);
    let currentHeading = '';

    for (const para of paras) {
      const { text } = paragraphText(para.element);
      const headingForAnchor = currentHeading;
      if (para.heading > 0) {
        const heading = text.trim();
        if (heading) currentHeading = heading;
      }

      for (const match of findPlaceholders(text)) {
        result.placeholders++;
        for (const issue of match.issues) {
          warn({
            code: issue.code,
            message: issue.message,
            part,
            paragraph: para.index,
            raw: match.raw,
          });
        }
        if (!match.name) continue;

        const key = normalizeKey(match.name);
        let field = index.get(key);

        if (!field) {
          const info = typeInfo(match.type);
          field = {
            key,
            label: match.name,
            type: match.type,
            typeName: info.name,
            control: info.control,
            required: true,
            occurrences: [],
          };
          index.set(key, field);
          result.fields.push(field);
          if (match.typeExplicit) explicitKeys.add(key);
        } else if (field.type !== match.type) {
          const wasExplicit = explicitKeys.has(key);
          if (!wasExplicit && match.typeExplicit) {
            setType(field, match.type);
            explicitKeys.add(key);
          } else if (wasExplicit && !match.typeExplicit) {
            // 保留已显式标注的类型。
          } else {
            warn({
              code: 'TYPE_CONFLICT',
              message: `字段「${field.label}」出现不同类型：${field.typeName} 与 ${typeInfo(match.type).name}，已按 ${field.typeName} 处理`,
              part,
              paragraph: para.index,
              raw: match.raw,
            });
          }
        } else if (match.typeExplicit) {
          explicitKeys.add(key);
        }

        const occurrence: Occurrence = {
          part,
          paragraph: para.index,
          tablePath: [...para.tablePath],
          heading: headingForAnchor || undefined,
          start: match.start,
          end: match.end,
          raw: match.raw,
          context: snippet(text),
        };
        field.occurrences.push(occurrence);
      }
    }
  }

  return result;
}

export function scanDocx(data: Uint8Array, file?: string): ScanResult {
  return scanPackage(openDocx(data), file);
}
