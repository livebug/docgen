import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { mergeScans, mergeType } from '../src/core/merge.ts';
import { scanDocx } from '../src/core/docx/scan.ts';
import type { Field, FieldType, ScanResult } from '../src/core/types.ts';

const fixtureScan = (name: string) =>
  scanDocx(new Uint8Array(readFileSync(`testdata/fixtures/${name}`)), name);

const fakeScan = (key: string, type: FieldType): ScanResult => ({
  fields: [
    {
      key,
      label: key,
      type,
      typeName: type,
      control: 'input',
      required: true,
      occurrences: [],
    } satisfies Field,
  ],
  warnings: [],
  parts: ['word/document.xml'],
  placeholders: 1,
});

describe('mergeType', () => {
  test('text family resolves to the richer type', () => {
    expect(mergeType('string', 'richtext')).toBe('richtext');
    expect(mergeType('paragraph', 'richtext')).toBe('richtext');
    expect(mergeType('heading', 'paragraph')).toBe('paragraph');
    expect(mergeType('heading', 'richtext')).toBe('richtext');
    expect(mergeType('string', 'heading')).toBe('heading');
  });

  test('specific type wins over default string', () => {
    expect(mergeType('string', 'date')).toBe('date');
    expect(mergeType('number', 'string')).toBe('number');
  });

  test('incompatible types conflict', () => {
    expect(mergeType('date', 'number')).toBeNull();
    expect(mergeType('image', 'table')).toBeNull();
    expect(mergeType('heading', 'date')).toBeNull();
  });
});

describe('mergeScans', () => {
  test('same template twice merges every field, occurrences doubled', () => {
    const result = mergeScans([
      { id: 'a', name: 'A.docx', scan: fixtureScan('basic.docx') },
      { id: 'b', name: 'B.docx', scan: fixtureScan('basic.docx') },
    ]);
    expect(result.fields.length).toBe(5);
    expect(result.conflicts).toEqual([]);
    expect(result.warnings).toEqual([]);
    for (const field of result.fields) {
      expect(field.templateIds).toEqual(['a', 'b']);
      expect(field.occurrences.length).toBe(2);
    }
    expect(result.fields[0].occurrences[0].templateName).toBe('A.docx');
  });

  test('union of fields, dedupe by normalized key', () => {
    const result = mergeScans([
      { id: 'a', name: 'A.docx', scan: fixtureScan('basic.docx') },
      { id: 'b', name: 'B.docx', scan: fixtureScan('advanced.docx') },
    ]);
    expect(result.fields.length).toBe(13);
    const orderNo = result.fields.find((f) => f.key === '任务单号');
    expect(orderNo?.occurrences.length).toBe(3);
    expect(orderNo?.templateIds).toEqual(['a', 'b']);
    expect(result.conflicts).toEqual([]);
    expect(result.warnings.length).toBe(3);
  });

  test('incompatible type is reported as conflict with all types', () => {
    const result = mergeScans([
      { id: 'a', name: 'A.docx', scan: fakeScan('金额', 'number') },
      { id: 'b', name: 'B.docx', scan: fakeScan('金额', 'image') },
    ]);
    expect(result.conflicts.length).toBe(1);
    expect(result.conflicts[0].label).toBe('金额');
    expect(result.conflicts[0].types.map((t) => t.type)).toEqual(['number', 'image']);
  });

  test('string + richtext upgrades and warns', () => {
    const result = mergeScans([
      { id: 'a', name: 'A.docx', scan: fakeScan('背景', 'string') },
      { id: 'b', name: 'B.docx', scan: fakeScan('背景', 'richtext') },
    ]);
    expect(result.fields[0].type).toBe('richtext');
    expect(result.warnings.map((w) => w.code)).toContain('TYPE_MERGED');
  });
});
