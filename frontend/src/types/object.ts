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

export type FormValue = string | number | boolean | null | undefined | FormData | FormValue[];
export type FormData = { [field: string]: FormValue };

export function isFormData(value: FormValue): value is FormData {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}
