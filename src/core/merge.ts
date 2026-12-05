import { typeInfo } from './placeholder.ts';
import type { Field, FieldType, Occurrence, ScanResult, ScanWarning } from './types.ts';

export interface MergedOccurrence extends Occurrence {
  templateId: string;
  templateName: string;
}

export interface MergedField extends Field {
  templateIds: string[];
  occurrences: MergedOccurrence[];
}

export interface MergeConflictType {
  templateId: string;
  templateName: string;
  type: FieldType;
  typeName: string;
}

export interface MergeConflict {
  key: string;
  label: string;
  types: MergeConflictType[];
}

export interface MergeResult {
  fields: MergedField[];
  warnings: Array<ScanWarning & { templateName?: string }>;
  conflicts: MergeConflict[];
}

export interface MergeInput {
  id: string;
  name: string;
  scan: ScanResult;
}

/** 合并两份字段类型；无法兼容时返回 null。 */
export function mergeType(a: FieldType, b: FieldType): FieldType | null {
  if (a === b) return a;

  // 字符串是最弱的默认类型，出现任何更具体的类型时让位。
  if (a === 'string') return b;
  if (b === 'string') return a;

  // 标题本质是带样式的文本，可与段落/富文本合并。
  if (a === 'heading' || b === 'heading') {
    const other = a === 'heading' ? b : a;
    if (other === 'paragraph' || other === 'richtext') return other;
    return null;
  }

  if ((a === 'paragraph' && b === 'richtext') || (a === 'richtext' && b === 'paragraph')) {
    return 'richtext';
  }

  return null;
}

/**
 * 合并多份模板的字段：
 * - 按归一化 key 去重，同名字段只保留一个；
 * - 记录每个字段来自哪些模板；
 * - 类型可兼容时提升，不兼容时进入 conflicts（阻断批量渲染）。
 */
export function mergeScans(inputs: MergeInput[]): MergeResult {
  const fields: MergedField[] = [];
  const byKey = new Map<string, MergedField>();
  const warnings: MergeResult['warnings'] = [];
  const conflictKeys = new Set<string>();

  for (const input of inputs) {
    for (const field of input.scan.fields) {
      const occurrences: MergedOccurrence[] = field.occurrences.map((occ) => ({
        ...occ,
        templateId: input.id,
        templateName: input.name,
      }));

      const existing = byKey.get(field.key);
      if (!existing) {
        const merged: MergedField = {
          ...field,
          occurrences,
          templateIds: [input.id],
        };
        byKey.set(field.key, merged);
        fields.push(merged);
        continue;
      }

      if (!existing.templateIds.includes(input.id)) existing.templateIds.push(input.id);
      existing.required = existing.required || field.required;

      const nextType = mergeType(existing.type, field.type);
      if (!nextType) {
        conflictKeys.add(field.key);
      } else if (nextType !== existing.type) {
        const info = typeInfo(nextType);
        warnings.push({
          code: 'TYPE_MERGED',
          message: `字段「${existing.label}」在多份模板中类型不同（${existing.typeName} / ${field.typeName}），已按 ${info.name} 处理`,
          part: field.occurrences[0]?.part,
          paragraph: field.occurrences[0]?.paragraph ?? 0,
          templateName: input.name,
        });
        existing.type = nextType;
        existing.typeName = info.name;
        existing.control = info.control;
      }

      existing.occurrences.push(...occurrences);
    }

    for (const warning of input.scan.warnings) {
      warnings.push({ ...warning, templateName: input.name });
    }
  }

  const conflicts: MergeConflict[] = [];
  for (const key of conflictKeys) {
    const field = byKey.get(key);
    if (!field) continue;
    const types: MergeConflictType[] = [];
    for (const input of inputs) {
      const candidate = input.scan.fields.find((f) => f.key === key);
      if (!candidate) continue;
      types.push({
        templateId: input.id,
        templateName: input.name,
        type: candidate.type,
        typeName: candidate.typeName,
      });
    }
    conflicts.push({ key, label: field.label, types });
  }

  return { fields, warnings, conflicts };
}
