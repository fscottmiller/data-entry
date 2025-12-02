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

export interface ObjectReference {
  object_id: string;
  schema: string;
  field_path: string;
  display_name: string;
}

export interface ReferenceList {
  object_id: string;
  reference_count: number;
  references: ObjectReference[];
}
