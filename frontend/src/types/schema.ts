export interface Schema {
  id: string;
  name: string;
  schema: string; // JSON Schema as string
  created_at: string;
  updated_at: string;
  version: number;
}

export interface SchemaInput {
  name: string;
  schema: string;
}

export type JSONSchema = boolean | JSONSchemaObject;

type SchemaType = 'array' | 'boolean' | 'integer' | 'null' | 'number' | 'object' | 'string';

export interface JSONSchemaObject {
  $schema?: string;
  type?: SchemaType | SchemaType[];
  title?: string;
  format?: string;
  properties?: Record<string, JSONSchema>;
  required?: string[];
  definitions?: Record<string, JSONSchema>;
  items?: JSONSchema | JSONSchema[];
  enum?: unknown[];
  minLength?: number;
  maxLength?: number;
  pattern?: string;
  minimum?: number;
  maximum?: number;
  'x-ordered'?: boolean;
  [keyword: string]: unknown;
}
