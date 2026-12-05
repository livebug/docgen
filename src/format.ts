import type { FieldType } from './types.ts';

export interface FormatOptions {
  dateFormat?: string;
  separator?: string;
  boolTrue?: string;
  boolFalse?: string;
}

export function formatDate(value: string, format = 'YYYY年M月D日'): string {
  const m = /^(\d{4})-(\d{1,2})-(\d{1,2})/.exec(value.trim());
  if (!m) return value;
  const [, y, mo, d] = m;
  const pad = (s: string) => s.padStart(2, '0');
  return format
    .replace(/YYYY/g, y)
    .replace(/MM/g, pad(mo))
    .replace(/M/g, String(Number(mo)))
    .replace(/DD/g, pad(d))
    .replace(/D/g, String(Number(d)));
}

export function formatValue(type: FieldType, value: unknown, options: FormatOptions = {}): string {
  if (value === null || value === undefined) return '';
  switch (type) {
    case 'date':
      return formatDate(String(value), options.dateFormat);
    case 'bool':
      return value ? (options.boolTrue ?? '是') : (options.boolFalse ?? '否');
    case 'multiselect':
      return Array.isArray(value) ? value.map(String).join(options.separator ?? '、') : String(value);
    default:
      return String(value);
  }
}
