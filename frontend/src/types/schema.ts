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

export interface ParsedSchema {
  $schema?: string;
  type: string;
  title?: string;
  properties?: Record<string, any>;
  required?: string[];
  definitions?: Record<string, any>;
  [key: string]: any;
}
