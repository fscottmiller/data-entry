export interface DataObject {
  id: string;
  schema_id: string;
  data: string; // JSON data as string
  created_at: string;
  updated_at: string;
  deleted_at?: string;
  version: number;
}

export interface ObjectInput {
  schema_id: string;
  data: string;
}
