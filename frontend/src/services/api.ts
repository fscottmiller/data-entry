import axios from 'axios';
import type { APIResponse } from '../types/api';
import type { Schema, SchemaInput } from '../types/schema';
import type { DataObject, ObjectInput, ReferenceList } from '../types/object';

const API_BASE_URL = 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Schema API
export const schemaAPI = {
  list: async (): Promise<Schema[]> => {
    const response = await api.get<APIResponse<Schema[]>>('/schemas');
    return response.data.data || [];
  },

  get: async (id: string): Promise<Schema> => {
    const response = await api.get<APIResponse<Schema>>(`/schemas/${id}`);
    return response.data.data;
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

  getObjects: async (id: string): Promise<DataObject[]> => {
    const response = await api.get<APIResponse<DataObject[]>>(`/schemas/${id}/objects`);
    return response.data.data || [];
  },
};

// Object API
export const objectAPI = {
  list: async (schemaId?: string): Promise<DataObject[]> => {
    const params = schemaId ? { schema_id: schemaId } : {};
    const response = await api.get<APIResponse<DataObject[]>>('/objects', { params });
    return response.data.data || [];
  },

  get: async (id: string): Promise<DataObject> => {
    const response = await api.get<APIResponse<DataObject>>(`/objects/${id}`);
    return response.data.data;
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

  getReferences: async (id: string): Promise<ReferenceList> => {
    const response = await api.get<APIResponse<ReferenceList>>(`/objects/${id}/references`);
    return response.data.data;
  },
};

// Validation API
export const validationAPI = {
  validate: async (schemaId: string, data: string): Promise<boolean> => {
    const response = await api.post<APIResponse<{ valid: boolean }>>('/validate', {
      schema_id: schemaId,
      data,
    });
    return response.data.data.valid;
  },
};

// Import/Export API
export const importExportAPI = {
  exportData: async (): Promise<any> => {
    const response = await api.get<APIResponse<any>>('/export');
    return response.data.data;
  },

  importData: async (data: any): Promise<void> => {
    await api.post('/import', data);
  },

  exportDB: async (): Promise<Blob> => {
    const response = await api.get('/export/db', { responseType: 'blob' });
    return response.data;
  },

  importDB: async (file: File): Promise<void> => {
    const formData = new FormData();
    formData.append('file', file);
    await api.post('/import/db', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
  },
};

export default api;
