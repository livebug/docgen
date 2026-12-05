import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { scanDocx } from '../src/core/docx/scan.ts';

const fixture = (name: string) => new Uint8Array(readFileSync(`testdata/fixtures/${name}`));

describe('scanDocx', () => {
  test('basic fixture fields and types', () => {
    const result = scanDocx(fixture('basic.docx'), 'basic.docx');
    expect(result.fields.map((f) => f.label)).toEqual(['任务单号', '日期', '创建人', '背景', '摘要']);
    expect(result.fields.map((f) => f.type)).toEqual(['string', 'date', 'string', 'richtext', 'paragraph']);
    expect(result.warnings).toEqual([]);
    expect(result.placeholders).toBe(5);
    expect(result.fields[0].occurrences[0].context).toContain('{{任务单号}}');
  });

  test('advanced fixture: table path, heading, header, typo', () => {
    const result = scanDocx(fixture('advanced.docx'), 'advanced.docx');
    const byLabel = new Map(result.fields.map((f) => [f.label, f]));

    for (const label of ['章节号', '小节标题', '任务单号', '备注：补充说明', '条目', '附件', '负责人', '文档编号', '页码']) {
      expect(byLabel.has(label)).toBe(true);
    }
    expect(byLabel.get('任务单号')?.occurrences.length).toBe(2);
    expect(byLabel.get('备注：补充说明')?.occurrences[0].tablePath.length).toBe(3);
    expect(byLabel.get('小节标题')?.type).toBe('heading');
    expect(byLabel.get('负责人')?.type).toBe('string');

    const codes = result.warnings.map((w) => w.code);
    expect(codes).toContain('TYPE_TYPO');
    expect(codes).toContain('EMPTY_PLACEHOLDER');
  });
});
