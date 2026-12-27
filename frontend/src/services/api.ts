import axios from 'axios';
import type { APIError, APIResponse } from '../types/api';
import type { Schema, SchemaInput } from '../types/schema';
import type { DataObject, ObjectInput } from '../types/object';

const API_BASE_URL = import.meta.env.DEV ? 'http://localhost:8080/api' : '/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export function getAPIError(error: unknown): APIError | null {
  return axios.isAxiosError<APIResponse<unknown>>(error) ? error.response?.data?.error ?? null : null;
}

// Schema API
export const schemaAPI = {
  list: async (): Promise<Schema[]> => {
    const response = await api.get<APIResponse<Schema[]>>('/schemas');
    return response.data.data || [];
  },

  create: async (input: SchemaInput): Promise<Schema> => {
    const response = await api.post<APIResponse<Schema>>('/schemas', input);
    return response.data.data;
  },

  update: async (id: string, input: SchemaInput): Promise<Schema> => {
    const response = await api.put<APIResponse<Schema>>(`/schemas/${id}`, input);
    return response.data.data;
  },

  delete: async (id: string): Promise<void> => {
    await api.delete(`/schemas/${id}`);
  },
};

// Object API
export const objectAPI = {
  list: async (schemaId?: string): Promise<DataObject[]> => {
    const params = schemaId ? { schema_id: schemaId } : {};
    const response = await api.get<APIResponse<DataObject[]>>('/objects', { params });
    return response.data.data || [];
  },

  create: async (input: ObjectInput): Promise<DataObject> => {
    const response = await api.post<APIResponse<DataObject>>('/objects', input);
    return response.data.data;
  },

  update: async (id: string, input: ObjectInput): Promise<DataObject> => {
    const response = await api.put<APIResponse<DataObject>>(`/objects/${id}`, input);
    return response.data.data;
  },

  delete: async (id: string): Promise<void> => {
    await api.delete(`/objects/${id}`);
  },
};
