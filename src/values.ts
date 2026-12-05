import { normalizeKey } from './placeholder.ts';

export function isEmptyValue(value: unknown): boolean {
  if (value === undefined || value === null) return true;
  if (typeof value === 'string') return value.trim().length === 0;
  if (Array.isArray(value)) return value.length === 0;
  if (typeof value === 'object') return Object.keys(value as object).length === 0;
  return false;
}

/** 把提交的 values 归一化为 key -> value，兼容大小写/空格差异。 */
export function normalizeValueMap(values: Record<string, unknown>): Map<string, unknown> {
  const map = new Map<string, unknown>();
  for (const [key, value] of Object.entries(values)) map.set(normalizeKey(key), value);
  return map;
}
