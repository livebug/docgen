import type { Element, Node as XmlNode, Text } from '@xmldom/xmldom';

export interface TextSeg {
  node: Text;
  run: Element | null;
  start: number;
  end: number;
}

/**
 * 提取段落纯文本，并记录每个 w:t 文本节点对应的字符区间。
 * 跳过文本框（w:txbxContent）和嵌套段落。
 */
export function paragraphText(paragraph: Element): { text: string; segs: TextSeg[] } {
  let text = '';
  const segs: TextSeg[] = [];

  const walk = (node: XmlNode, run: Element | null) => {
    for (let child = node.firstChild; child; child = child.nextSibling) {
      if (child.nodeType !== 1) continue;
      const el = child as Element;
      switch (el.localName) {
        case 'txbxContent':
          continue;
        case 'p':
          continue;
        case 'r':
          walk(el, el);
          continue;
        case 't': {
          for (let tn = el.firstChild; tn; tn = tn.nextSibling) {
            if (tn.nodeType !== 3 && tn.nodeType !== 4) continue;
            const value = tn.nodeValue ?? '';
            const start = text.length;
            text += value;
            segs.push({ node: tn as Text, run, start, end: text.length });
          }
          continue;
        }
        case 'tab':
          text += '\t';
          continue;
        case 'br':
        case 'cr':
          text += '\n';
          continue;
        case 'noBreakHyphen':
          text += '-';
          continue;
        default:
          walk(el, run);
      }
    }
  };

  walk(paragraph, null);
  return { text, segs };
}

/** 只取一个元素下的 w:t 文本（用于 run 级重建）。 */
export function runText(run: Element): string {
  let text = '';
  for (let c = run.firstChild; c; c = c.nextSibling) {
    if (c.nodeType !== 1) continue;
    const el = c as Element;
    if (el.localName === 't') text += el.textContent ?? '';
    else if (el.localName === 'tab') text += '\t';
    else if (el.localName === 'br' || el.localName === 'cr') text += '\n';
  }
  return text;
}
