export type FieldType =
  | 'string'
  | 'paragraph'
  | 'richtext'
  | 'number'
  | 'date'
  | 'select'
  | 'multiselect'
  | 'bool'
  | 'list'
  | 'table'
  | 'image'
  | 'heading';

export interface Occurrence {
  part: string;
  paragraph: number;
  tablePath: number[];
  heading?: string;
  start: number;
  end: number;
  raw: string;
  context?: string;
  templateId?: string;
  templateName?: string;
}

export interface Field {
  key: string;
  label: string;
  type: FieldType;
  typeName: string;
  control: string;
  required: boolean;
  occurrences: Occurrence[];
}

export interface Warning {
  code: string;
  message: string;
  part?: string;
  paragraph: number;
  raw?: string;
  templateName?: string;
}

export interface Template {
  id: string;
  name: string;
  fieldCount: number;
  placeholders: number;
  fields: Field[];
  warnings: Warning[];
  createdAt: string;
}

export interface Group {
  id: string;
  name: string;
  fields: Field[];
}

export type Layout = 'tab' | 'long';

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

export interface MergeResponse {
  ok: boolean;
  fields: Field[];
  warnings: Warning[];
  conflicts: MergeConflict[];
  templates: Array<{ id: string; name: string }>;
}
