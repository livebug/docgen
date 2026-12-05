import { DOMParser, XMLSerializer } from '@xmldom/xmldom';
import type { Document, Element, Node as XmlNode } from '@xmldom/xmldom';

export const NS = {
  w: 'http://schemas.openxmlformats.org/wordprocessingml/2006/main',
  r: 'http://schemas.openxmlformats.org/officeDocument/2006/relationships',
  xml: 'http://www.w3.org/XML/1998/namespace',
} as const;

export function parseXml(data: Uint8Array, part?: string): Document {
  const text = new TextDecoder('utf-8', { fatal: false }).decode(data).replace(/^\uFEFF/, '');
  let firstError: string | null = null;

  let doc: Document;
  try {
    doc = new DOMParser({
      onError: (level, msg) => {
        if ((level === 'error' || level === 'fatalError') && !firstError) firstError = msg;
      },
    }).parseFromString(text, 'text/xml');
  } catch (err) {
    throw new Error(`XML 解析失败${part ? `（${part}）` : ''}: ${err instanceof Error ? err.message : String(err)}`);
  }

  if (firstError) throw new Error(`XML 解析失败${part ? `（${part}）` : ''}: ${firstError}`);
  if (!doc.documentElement) throw new Error(`XML 为空${part ? `（${part}）` : ''}`);
  return doc;
}

export function serializeXml(doc: Document): Uint8Array {
  return new TextEncoder().encode(new XMLSerializer().serializeToString(doc));
}

/** 创建 WordprocessingML 元素（w: 前缀）。 */
export function createEl(doc: Document, local: string): Element {
  return doc.createElementNS(NS.w, `w:${local}`);
}

/** 读取本地名匹配的属性（忽略前缀）。 */
export function attr(node: Element, local: string): string | null {
  const attrs = node.attributes;
  for (let i = 0; i < attrs.length; i++) {
    const a = attrs.item(i);
    if (a && a.localName === local) return a.value;
  }
  return null;
}

export function setWAttr(node: Element, local: string, value: string): void {
  node.setAttributeNS(NS.w, `w:${local}`, value);
}

export function child(node: Element | null, local: string): Element | null {
  if (!node) return null;
  for (let c = node.firstChild; c; c = c.nextSibling) {
    if (c.nodeType === 1 && (c as Element).localName === local) return c as Element;
  }
  return null;
}

export function children(node: Element | null, local?: string): Element[] {
  const out: Element[] = [];
  if (!node) return out;
  for (let c = node.firstChild; c; c = c.nextSibling) {
    if (c.nodeType !== 1) continue;
    const el = c as Element;
    if (!local || el.localName === local) out.push(el);
  }
  return out;
}

export function elementText(node: XmlNode): string {
  let text = '';
  const walk = (n: XmlNode) => {
    for (let c = n.firstChild; c; c = c.nextSibling) {
      if (c.nodeType === 3 || c.nodeType === 4) text += c.nodeValue ?? '';
      else if (c.nodeType === 1) walk(c);
    }
  };
  walk(node);
  return text;
}

/** 创建带 xml:space="preserve" 的文本 run。 */
export function createRun(doc: Document, text: string, rPr?: Element | null): Element {
  const run = createEl(doc, 'r');
  if (rPr) run.appendChild(rPr.cloneNode(true) as Element);
  const lines = text.split('\n');
  lines.forEach((line, i) => {
    if (i > 0) run.appendChild(createEl(doc, 'br'));
    if (line.length > 0) {
      const t = createEl(doc, 't');
      t.setAttributeNS(NS.xml, 'xml:space', 'preserve');
      t.appendChild(doc.createTextNode(line));
      run.appendChild(t);
    }
  });
  return run;
}
