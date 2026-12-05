import type { Document, Element, Node as XmlNode } from '@xmldom/xmldom';
import { formatValue, type FormatOptions } from '../format.ts';
import { findPlaceholders, normalizeKey } from '../placeholder.ts';
import type { FieldType, PlaceholderMatch } from '../types.ts';
import { blocksToXml, htmlToBlocks, htmlToInlineRuns, runsToXml, type BlockSpec } from './richtext.ts';
import { collectParagraphs } from './scan.ts';
import { paragraphText, type TextSeg } from './text.ts';
import { openDocx, saveDocx, textParts, type DocxPackage } from './zip.ts';
import { child, createRun, parseXml, serializeXml } from './xml.ts';

export interface RenderOptions {
  /** 表单推断出的类型（优先于占位符里写的类型）。key 会被归一化。 */
  types?: Record<string, FieldType>;
  format?: FormatOptions;
}

const normalizedMap = (values: Record<string, unknown>): Map<string, unknown> => {
  const map = new Map<string, unknown>();
  for (const [key, value] of Object.entries(values)) map.set(normalizeKey(key), value);
  return map;
};

const typeMapOf = (types?: Record<string, FieldType>): Map<string, FieldType> => {
  const map = new Map<string, FieldType>();
  for (const [key, value] of Object.entries(types ?? {})) map.set(normalizeKey(key), value);
  return map;
};

const findFirstRun = (node: Element): Element | null => {
  for (let c = node.firstChild; c; c = c.nextSibling) {
    if (c.nodeType !== 1) continue;
    const el = c as Element;
    if (el.localName === 'r') return el;
    if (el.localName === 'p' || el.localName === 'txbxContent') continue;
    const found = findFirstRun(el);
    if (found) return found;
  }
  return null;
};

const baseRPrOf = (paragraph: Element): Element | null => {
  const run = findFirstRun(paragraph);
  return run ? child(run, 'rPr') : null;
};

const isBlockOnly = (text: string, match: PlaceholderMatch): boolean =>
  text.slice(0, match.start).trim() === '' && text.slice(match.end).trim() === '';

const buildValueRuns = (
  doc: Document,
  type: FieldType,
  value: unknown,
  baseRPr: Element | null,
  options: RenderOptions
): Element[] => {
  if (type === 'richtext') {
    const html = String(value ?? '');
    const runs = htmlToInlineRuns(html);
    return runsToXml(doc, runs, baseRPr);
  }

  if (type === 'list' && Array.isArray(value)) {
    const joined = value.map(String).join('、');
    return [createRun(doc, joined, baseRPr)];
  }

  const text = formatValue(type, value, options.format);
  return text ? [createRun(doc, text, baseRPr)] : [];
};

const replacePlainAcrossSegments = (segments: TextSeg[], match: PlaceholderMatch, replacement: string): void => {
  for (let i = segments.length - 1; i >= 0; i--) {
    const seg = segments[i];
    const from = Math.max(match.start, seg.start);
    const to = Math.min(match.end, seg.end);
    const data = seg.node.nodeValue ?? '';
    seg.node.nodeValue = data.slice(0, from - seg.start) + data.slice(to - seg.start);
  }

  const first = segments[0];
  const local = match.start - first.start;
  const data = first.node.nodeValue ?? '';
  first.node.nodeValue = data.slice(0, local) + replacement + data.slice(local);
};

function replaceInline(
  doc: Document,
  paragraph: Element,
  segments: TextSeg[],
  match: PlaceholderMatch,
  type: FieldType,
  value: unknown,
  options: RenderOptions
): void {
  const overlapping = segments.filter((s) => s.end > match.start && s.start < match.end);
  if (!overlapping.length) return;

  const first = overlapping[0];
  const last = overlapping[overlapping.length - 1];
  const firstRun = first.run;
  const lastRun = last.run;

  if (!firstRun || !lastRun || !firstRun.parentNode || firstRun.parentNode !== lastRun.parentNode) {
    const replacement =
      type === 'richtext'
        ? htmlToInlineRuns(String(value ?? ''))
            .map((r) => r.text)
            .join('')
        : formatValue(type, value, options.format);
    replacePlainAcrossSegments(overlapping, match, replacement);
    return;
  }

  const prefix = (first.node.nodeValue ?? '').slice(0, match.start - first.start);
  const suffix = (last.node.nodeValue ?? '').slice(match.end - last.start);
  const firstRPr = child(firstRun, 'rPr');
  const lastRPr = child(lastRun, 'rPr');
  const parent = firstRun.parentNode;

  const replacementNodes: XmlNode[] = [];
  if (prefix) replacementNodes.push(createRun(doc, prefix, firstRPr));
  replacementNodes.push(...buildValueRuns(doc, type, value, firstRPr, options));
  if (suffix) replacementNodes.push(createRun(doc, suffix, lastRPr));

  for (const node of replacementNodes) parent.insertBefore(node, firstRun);

  // 删除命中范围内的 run（保留期间的非 run 节点，如书签）。
  let node: XmlNode | null = firstRun;
  while (node) {
    const next: XmlNode | null = node.nextSibling;
    if (node.nodeType === 1 && (node as Element).localName === 'r') parent.removeChild(node);
    if (node === lastRun) break;
    node = next;
  }

  void paragraph;
}

function replaceRichBlock(doc: Document, paragraph: Element, html: string): void {
  const blocks = htmlToBlocks(html);
  const parent = paragraph.parentNode;
  if (!parent) return;

  if (!blocks.length) {
    parent.removeChild(paragraph);
    return;
  }

  const pPr = child(paragraph, 'pPr');
  const baseRPr = baseRPrOf(paragraph);
  const paragraphs = blocksToXml(doc, blocks, pPr, baseRPr);
  for (const p of paragraphs) parent.insertBefore(p, paragraph);
  parent.removeChild(paragraph);
}

function replaceListBlock(doc: Document, paragraph: Element, value: unknown): void {
  const items = Array.isArray(value)
    ? value.map((v) => String(v)).filter((v) => v.trim().length > 0)
    : String(value ?? '')
        .split('\n')
        .filter((v) => v.trim().length > 0);

  const parent = paragraph.parentNode;
  if (!parent) return;

  if (!items.length) {
    parent.removeChild(paragraph);
    return;
  }

  const blocks: BlockSpec[] = items.map((text, index) => ({
    kind: 'li',
    runs: [{ text, style: {} }],
    ordered: false,
    index,
  }));
  const pPr = child(paragraph, 'pPr');
  const baseRPr = baseRPrOf(paragraph);
  for (const p of blocksToXml(doc, blocks, pPr, baseRPr)) parent.insertBefore(p, paragraph);
  parent.removeChild(paragraph);
}

/** 渲染单个段落，返回是否发生修改。 */
function renderParagraph(
  doc: Document,
  paragraph: Element,
  values: Map<string, unknown>,
  types: Map<string, FieldType>,
  options: RenderOptions
): boolean {
  let changed = false;

  for (let guard = 0; guard < 200; guard++) {
    if (!paragraph.parentNode) return changed;

    const { text, segs } = paragraphText(paragraph);
    const matches = findPlaceholders(text).filter((m) => m.name && values.has(normalizeKey(m.name)));
    if (!matches.length) return changed;

    const match = matches[0];
    const key = normalizeKey(match.name);
    const value = values.get(key);
    const type = types.get(key) ?? match.type;
    const blockOnly = isBlockOnly(text, match);

    if (type === 'richtext' && blockOnly) {
      replaceRichBlock(doc, paragraph, String(value ?? ''));
      return true;
    }

    if (type === 'list' && blockOnly) {
      replaceListBlock(doc, paragraph, value);
      return true;
    }

    replaceInline(doc, paragraph, segs, match, type, value, options);
    changed = true;
  }

  return changed;
}

export function renderPackage(pkg: DocxPackage, values: Record<string, unknown>, options: RenderOptions = {}): DocxPackage {
  const valueMap = normalizedMap(values);
  const typeMap = typeMapOf(options.types);

  for (const part of textParts(pkg)) {
    const data = pkg.files[part];
    if (!data) continue;

    const doc = parseXml(data, part);
    const root = doc.documentElement;
    if (!root) continue;
    const paragraphs = collectParagraphs(root);

    let changed = false;
    for (let i = paragraphs.length - 1; i >= 0; i--) {
      if (renderParagraph(doc, paragraphs[i].element, valueMap, typeMap, options)) changed = true;
    }
    if (changed) pkg.files[part] = serializeXml(doc);
  }

  return pkg;
}

export function renderDocx(
  data: Uint8Array,
  values: Record<string, unknown>,
  options: RenderOptions = {}
): Uint8Array {
  const pkg = openDocx(data);
  renderPackage(pkg, values, options);
  return saveDocx(pkg);
}
