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

export interface TypeInfo {
  id: FieldType;
  name: string;
  aliases: string[];
  control: string;
  large: boolean;
  description: string;
  example: unknown;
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

export interface Occurrence {
  part: string;
  paragraph: number;
  tablePath: number[];
  heading?: string;
  start: number;
  end: number;
  raw: string;
  context?: string;
}

export interface ScanWarning {
  code: string;
  message: string;
  part?: string;
  paragraph: number;
  raw?: string;
}

export interface ScanResult {
  file?: string;
  fields: Field[];
  warnings: ScanWarning[];
  parts: string[];
  placeholders: number;
}

export interface Issue {
  code: string;
  message: string;
  suggest?: FieldType;
}

export interface PlaceholderMatch {
  start: number;
  end: number;
  raw: string;
  name: string;
  type: FieldType;
  typeExplicit: boolean;
  issues: Issue[];
}
