import { NodeType, parse, type HTMLElement, type Node as HtmlNode } from 'node-html-parser';
import type { Document, Element } from '@xmldom/xmldom';
import { child, createEl, setWAttr } from './xml.ts';

export interface RunStyle {
  bold?: boolean;
  italic?: boolean;
  underline?: boolean;
  strike?: boolean;
  color?: string;
  size?: number; // 半磅
}

export interface RunSpec {
  text: string;
  style: RunStyle;
}

export interface BlockSpec {
  kind: 'p' | 'li';
  runs: RunSpec[];
  ordered?: boolean;
  index?: number;
}

const COLOR_NAMES: Record<string, string> = {
  black: '000000',
  red: 'C00000',
  blue: '0563C1',
  green: '008000',
  gray: '808080',
  grey: '808080',
  orange: 'FF8C00',
  purple: '800080',
  white: 'FFFFFF',
};

function normalizeColor(input: string): string | null {
  const value = input.trim().toLowerCase();
  if (!value) return null;
  if (COLOR_NAMES[value]) return COLOR_NAMES[value];

  const hex = /^#([0-9a-f]{3}|[0-9a-f]{6})$/.exec(value);
  if (hex) {
    const h = hex[1];
    return (h.length === 3 ? h.split('').map((c) => c + c).join('') : h).toUpperCase();
  }

  const rgb = /^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})/.exec(value);
  if (rgb) {
    const toHex = (n: number) => Math.min(255, Math.max(0, n)).toString(16).padStart(2, '0');
    return `${toHex(Number(rgb[1]))}${toHex(Number(rgb[2]))}${toHex(Number(rgb[3]))}`.toUpperCase();
  }
  return null;
}

function styleColor(styleAttr: string | undefined): string | undefined {
  if (!styleAttr) return undefined;
  const m = /(?:^|;)\s*color\s*:\s*([^;]+)/i.exec(styleAttr);
  return m ? normalizeColor(m[1]) ?? undefined : undefined;
}

function sameStyle(a: RunStyle, b: RunStyle): boolean {
  return (
    !!a.bold === !!b.bold &&
    !!a.italic === !!b.italic &&
    !!a.underline === !!b.underline &&
    !!a.strike === !!b.strike &&
    a.color === b.color &&
    a.size === b.size
  );
}

function pushRun(out: RunSpec[], text: string, style: RunStyle) {
  if (!text) return;
  const last = out[out.length - 1];
  if (last && sameStyle(last.style, style)) last.text += text;
  else out.push({ text, style: { ...style } });
}

function inlineRuns(nodes: HtmlNode[], style: RunStyle): RunSpec[] {
  const out: RunSpec[] = [];

  for (const node of nodes) {
    if (node.nodeType === NodeType.TEXT_NODE) {
      pushRun(out, node.text.replace(/\u00a0/g, ' '), style);
      continue;
    }
    if (node.nodeType !== NodeType.ELEMENT_NODE) continue;

    const el = node as HTMLElement;
    const tag = el.tagName.toLowerCase();

    if (tag === 'br') {
      pushRun(out, '\n', style);
      continue;
    }
    if (tag === 'script' || tag === 'style' || tag === 'head') continue;

    let next: RunStyle = style;
    switch (tag) {
      case 'b':
      case 'strong':
        next = { ...style, bold: true };
        break;
      case 'i':
      case 'em':
        next = { ...style, italic: true };
        break;
      case 'u':
        next = { ...style, underline: true };
        break;
      case 's':
      case 'strike':
      case 'del':
        next = { ...style, strike: true };
        break;
      case 'a':
        next = { ...style, color: '0563C1', underline: true };
        break;
      case 'span':
      case 'font': {
        const color = styleColor(el.getAttribute('style'));
        if (color) next = { ...style, color };
        break;
      }
      case 'img': {
        const alt = el.getAttribute('alt');
        if (alt) pushRun(out, alt, style);
        continue;
      }
      default:
        break;
    }

    out.push(...inlineRuns(el.childNodes, next));
  }

  return out;
}

const headingStyle = (level: number): RunStyle => ({
  bold: true,
  size: [32, 28, 26, 24, 22, 21][Math.min(5, Math.max(0, level - 1))],
});

const hasContent = (runs: RunSpec[]): boolean => runs.some((r) => r.text.trim().length > 0);

/** 把受控 HTML 子集转成块级结构（段落 + 列表项）。 */
export function htmlToBlocks(html: string): BlockSpec[] {
  if (!html || !html.trim()) return [];

  const root = parse(html, { comment: false });
  root.querySelectorAll('script,style,head').forEach((n) => n.remove());

  const blocks: BlockSpec[] = [];
  let pending: RunSpec[] = [];

  const flush = () => {
    if (hasContent(pending)) blocks.push({ kind: 'p', runs: pending });
    pending = [];
  };

  const handleBlock = (el: HTMLElement) => {
    const tag = el.tagName.toLowerCase();
    if (/^h[1-6]$/.test(tag)) {
      flush();
      const runs = inlineRuns(el.childNodes, headingStyle(Number(tag[1])));
      if (hasContent(runs)) blocks.push({ kind: 'p', runs });
      return true;
    }
    if (tag === 'p' || tag === 'div' || tag === 'blockquote' || tag === 'pre') {
      flush();
      const runs = inlineRuns(el.childNodes, {});
      if (hasContent(runs)) blocks.push({ kind: 'p', runs });
      return true;
    }
    if (tag === 'ul' || tag === 'ol') {
      flush();
      const items = el.childNodes.filter(
        (n): n is HTMLElement => n.nodeType === NodeType.ELEMENT_NODE && (n as HTMLElement).tagName.toLowerCase() === 'li'
      );
      items.forEach((li, index) => {
        const runs = inlineRuns(li.childNodes, {});
        if (hasContent(runs)) blocks.push({ kind: 'li', runs, ordered: tag === 'ol', index });
      });
      return true;
    }
    if (tag === 'li') {
      flush();
      const runs = inlineRuns(el.childNodes, {});
      if (hasContent(runs)) blocks.push({ kind: 'li', runs, ordered: false, index: 0 });
      return true;
    }
    return false;
  };

  for (const node of root.childNodes) {
    if (node.nodeType === NodeType.TEXT_NODE) {
      pushRun(pending, node.text.replace(/\u00a0/g, ' '), {});
      continue;
    }
    if (node.nodeType !== NodeType.ELEMENT_NODE) continue;
    const el = node as HTMLElement;
    if (!handleBlock(el)) {
      pending.push(...inlineRuns([el], {}));
    }
  }
  flush();

  return blocks;
}

/** 行内场景：把块级 HTML 压平成 run 序列，用换行分隔。 */
export function htmlToInlineRuns(html: string): RunSpec[] {
  const blocks = htmlToBlocks(html);
  const out: RunSpec[] = [];
  blocks.forEach((block, i) => {
    if (i > 0) {
      const last = out[out.length - 1];
      if (last) last.text += '\n';
      else out.push({ text: '\n', style: {} });
    }
    for (const run of block.runs) {
      const last = out[out.length - 1];
      if (last && sameStyle(last.style, run.style)) last.text += run.text;
      else out.push({ text: run.text, style: { ...run.style } });
    }
  });
  return out;
}

export function htmlToText(html: string): string {
  if (!html) return '';
  return parse(html).textContent.replace(/\u00a0/g, ' ').trim();
}

function applyStyle(doc: Document, base: Element | null, style: RunStyle): Element | null {
  const hasStyle = !!(style.bold || style.italic || style.underline || style.strike || style.color || style.size);
  if (!hasStyle) return base;

  const rPr = base ?? createEl(doc, 'rPr');
  const ensure = (local: string): Element => {
    const existing = child(rPr, local);
    if (existing) return existing;
    const el = createEl(doc, local);
    rPr.appendChild(el);
    return el;
  };

  if (style.bold) ensure('b');
  if (style.italic) ensure('i');
  if (style.underline) setWAttr(ensure('u'), 'val', 'single');
  if (style.strike) ensure('strike');
  if (style.color) setWAttr(ensure('color'), 'val', style.color);
  if (style.size) setWAttr(ensure('sz'), 'val', String(style.size));
  return rPr;
}

function appendText(doc: Document, run: Element, text: string): void {
  text.split('\n').forEach((line, i) => {
    if (i > 0) run.appendChild(createEl(doc, 'br'));
    if (!line.length) return;
    const t = createEl(doc, 't');
    t.setAttributeNS('http://www.w3.org/XML/1998/namespace', 'xml:space', 'preserve');
    t.appendChild(doc.createTextNode(line));
    run.appendChild(t);
  });
}

/** 把 run 序列转成 w:r 元素。 */
export function runsToXml(doc: Document, runs: RunSpec[], baseRPr?: Element | null): Element[] {
  const out: Element[] = [];
  for (const spec of runs) {
    if (!spec.text) continue;
    const run = createEl(doc, 'r');
    const rPr = applyStyle(doc, baseRPr ? (baseRPr.cloneNode(true) as Element) : null, spec.style);
    if (rPr) run.appendChild(rPr);
    appendText(doc, run, spec.text);
    out.push(run);
  }
  return out;
}

/** 块级结构转成 w:p 元素；pPrTemplate 用于继承原段落样式。 */
export function blocksToXml(
  doc: Document,
  blocks: BlockSpec[],
  pPrTemplate?: Element | null,
  baseRPr?: Element | null
): Element[] {
  const out: Element[] = [];
  for (const block of blocks) {
    const p = createEl(doc, 'p');
    if (pPrTemplate) p.appendChild(pPrTemplate.cloneNode(true) as Element);

    if (block.kind === 'li') {
      let pPr =
        p.firstChild && (p.firstChild as Element).localName === 'pPr' ? (p.firstChild as Element) : null;
      if (!pPr) {
        pPr = createEl(doc, 'pPr');
        p.insertBefore(pPr, p.firstChild);
      }
      let ind: Element | null = null;
      for (let c = pPr.firstChild; c; c = c.nextSibling) {
        if (c.nodeType === 1 && (c as Element).localName === 'ind') {
          ind = c as Element;
          break;
        }
      }
      if (!ind) {
        ind = createEl(doc, 'ind');
        pPr.appendChild(ind);
      }
      setWAttr(ind, 'left', '720');
      setWAttr(ind, 'hanging', '360');

      const prefix = block.ordered ? `${(block.index ?? 0) + 1}. ` : '• ';
      const prefixRun = createEl(doc, 'r');
      appendText(doc, prefixRun, prefix);
      p.appendChild(prefixRun);
    }

    for (const run of runsToXml(doc, block.runs, baseRPr)) p.appendChild(run);
    out.push(p);
  }
  return out;
}
