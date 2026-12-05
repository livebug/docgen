import { describe, expect, test } from 'bun:test';
import { findPlaceholders, normalizeKey, parsePlaceholder, suggestType, lookupType } from '../src/core/placeholder.ts';
import type { FieldType } from '../src/core/types.ts';

describe('parsePlaceholder', () => {
  const cases: Array<[string, string, FieldType, boolean, string[]]> = [
    ['任务单号', '任务单号', 'string', false, []],
    ['ID：字符串', 'ID', 'string', true, []],
    ['日期:日期', '日期', 'date', true, []],
    ['背景：富文本', '背景', 'richtext', true, []],
    ['摘要: 段落', '摘要', 'paragraph', true, []],
    [' 任务单号 ： 字符串 ', '任务单号', 'string', true, []],
    ['备注：补充说明', '备注：补充说明', 'string', false, []],
    ['备注：', '备注', 'string', false, []],
    ['a:b:c', 'a:b:c', 'string', false, []],
    ['日期：日期：日期', '日期：日期', 'date', true, []],
    ['负责人：字符传', '负责人', 'string', true, ['TYPE_TYPO']],
    ['字段：字符', '字段', 'string', true, ['TYPE_TYPO']],
    ['：字符串', '', 'string', false, ['EMPTY_NAME']],
    ['   ', '', 'string', false, ['EMPTY_PLACEHOLDER']],
  ];

  for (const [input, name, type, explicit, codes] of cases) {
    test(input, () => {
      const parsed = parsePlaceholder(input);
      expect(parsed.name).toBe(name);
      expect(parsed.type).toBe(type);
      expect(parsed.typeExplicit).toBe(explicit);
      expect(parsed.issues.map((i) => i.code)).toEqual(codes);
    });
  }
});

test('findPlaceholders handles adjacency and empties', () => {
  const matches = findPlaceholders('前{{甲}}中{{乙：日期}}后{{}}');
  expect(matches.map((m) => m.raw)).toEqual(['{{甲}}', '{{乙：日期}}', '{{}}']);
  expect(matches[1].type).toBe('date');
  expect(matches[2].issues[0].code).toBe('EMPTY_PLACEHOLDER');
});

test('normalizeKey folds spaces and ASCII case', () => {
  expect(normalizeKey('  Task   ID ')).toBe('task id');
  expect(normalizeKey('任务单号')).not.toBe(normalizeKey('任务 单号'));
});

test('type aliases and suggestions', () => {
  expect(lookupType('复杂段落')).toBe('richtext');
  expect(lookupType('照片')).toBe('image');
  expect(suggestType('字符传')?.type).toBe('string');
});
