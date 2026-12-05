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
