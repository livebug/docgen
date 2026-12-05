import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { collectParagraphs } from '../src/core/docx/scan.ts';
import { paragraphText } from '../src/core/docx/text.ts';
import { openDocx } from '../src/core/docx/zip.ts';
import { parseXml } from '../src/core/docx/xml.ts';
import { renderDocx } from '../src/core/docx/render.ts';
import { scanDocx } from '../src/core/docx/scan.ts';

const fixture = (name: string) => new Uint8Array(readFileSync(`testdata/fixtures/${name}`));

function documentText(data: Uint8Array): { text: string; xml: string } {
  const pkg = openDocx(data);
  const xmlBytes = pkg.files['word/document.xml'];
  if (!xmlBytes) throw new Error('missing document.xml');
  const doc = parseXml(xmlBytes);
  const root = doc.documentElement;
  if (!root) throw new Error('missing root');
  const text = collectParagraphs(root)
    .map((p) => paragraphText(p.element).text)
    .join('\n');
  return { text, xml: new TextDecoder().decode(xmlBytes) };
}

describe('renderDocx', () => {
  test('basic fixture: text, date, rich text, multi-line paragraph', () => {
    const out = renderDocx(fixture('basic.docx'), {
      任务单号: 'TASK-2026-001',
      日期: '2026-12-05',
      创建人: '张三',
      背景:
        '<p>为提升交付效率，<b>启动</b>本工具建设。</p><ul><li>模板自动解析</li><li>同名字段复用</li></ul>',
      摘要: '第一段\n第二段',
    });

    const { text, xml } = documentText(out);
    expect(text).toContain('TASK-2026-001');
    expect(text).toContain('2026年12月5日');
    expect(text).toContain('张三');
    expect(text).toContain('启动');
    expect(text).toContain('• 模板自动解析');
    expect(text).toContain('第一段\n第二段');
    expect(text).not.toContain('{{');

    expect(xml).toMatch(/<w:b\b/);
    expect(xml).toMatch(/<w:br\b/);

    const rescanned = scanDocx(out);
    expect(rescanned.placeholders).toBe(0);
    expect(rescanned.fields).toEqual([]);
  });

  test('rich text: color and ordered list', () => {
    const out = renderDocx(fixture('basic.docx'), {
      任务单号: 'T1',
      日期: '2026-12-05',
      创建人: '李四',
      背景:
        '<h2>标题</h2><p><span style="color: rgb(192, 0, 0)">红色</span>与<i>斜体</i></p><ol><li>第一步</li><li>第二步</li></ol>',
      摘要: '摘要',
    });

    const { text, xml } = documentText(out);
    expect(text).toContain('标题');
    expect(text).toContain('红色');
    expect(text).toContain('1. 第一步');
    expect(xml).toContain('w:val="C00000"');
    expect(xml).toMatch(/<w:i\b/);
    expect(xml).toMatch(/<w:sz\b/);
  });

  test('header/footer values are replaced', () => {
    const out = renderDocx(fixture('advanced.docx'), {
      文档编号: 'DOC-2026-001',
      页码: '1',
    });
    const pkg = openDocx(out);
    const partText = (name: string) => {
      const doc = parseXml(pkg.files[name]);
      const root = doc.documentElement;
      if (!root) throw new Error('missing root');
      return collectParagraphs(root)
        .map((p) => paragraphText(p.element).text)
        .join('\n');
    };
    expect(partText('word/header1.xml')).toContain('DOC-2026-001');
    expect(partText('word/header1.xml')).not.toContain('{{文档编号}}');
    expect(partText('word/footer1.xml')).toContain('第 1 页');
  });
});
