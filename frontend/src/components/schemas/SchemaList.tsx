import { useState } from 'react';
import { useSchemas, useDeleteSchema } from '../../hooks/useSchemas';
import SchemaEditor from './SchemaEditor';
import { getAPIError } from '../../services/api';
import type { Schema } from '../../types/schema';

export default function SchemaList() {
  const { data: schemas, isLoading, error } = useSchemas();
  const deleteSchema = useDeleteSchema();
  const [showEditor, setShowEditor] = useState(false);
  const [editingSchema, setEditingSchema] = useState<Schema | null>(null);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState<string | null>(null);

  const handleEdit = (schema: Schema) => {
    setEditingSchema(schema);
    setShowEditor(true);
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteSchema.mutateAsync(id);
      setShowDeleteConfirm(null);
    } catch (error) {
      alert(getAPIError(error)?.message || 'Failed to delete schema');
    }
  };

  const handleCloseEditor = () => {
    setShowEditor(false);
    setEditingSchema(null);
  };

  if (isLoading) {
    return <div className="loading">Loading schemas...</div>;
  }

  if (error) {
    return <div className="error">Error loading schemas: {(error as Error).message}</div>;
  }

  return (
    <div>
      <div className="page-header">
        <h2>Schemas</h2>
        <button className="btn" onClick={() => setShowEditor(true)}>
          + New Schema
        </button>
      </div>

      {!schemas || schemas.length === 0 ? (
        <div className="empty-state">
          <p>No schemas yet. Create your first schema to get started!</p>
        </div>
      ) : (
        <div className="list">
          {schemas.map((schema) => (
            <div key={schema.id} className="card">
              <h3>{schema.name}</h3>
              <p>
                <small>
                  Created: {new Date(schema.created_at).toLocaleDateString()}
                  {' • '}
                  Version: {schema.version}
                </small>
              </p>

              <div className="card-actions">
                <button
                  className="btn btn-secondary"
                  onClick={() => handleEdit(schema)}
                >
                  Edit
                </button>
                <button
                  className="btn btn-danger"
                  onClick={() => setShowDeleteConfirm(schema.id)}
                >
                  Delete
                </button>
              </div>

              {showDeleteConfirm === schema.id && (
                <div style={{ marginTop: '1rem', padding: '1rem', background: '#333', borderRadius: '4px' }}>
                  <p>Are you sure you want to delete this schema?</p>
                  <div style={{ display: 'flex', gap: '0.5rem' }}>
                    <button
                      className="btn btn-danger"
                      onClick={() => handleDelete(schema.id)}
                      disabled={deleteSchema.isPending}
                    >
                      {deleteSchema.isPending ? 'Deleting...' : 'Yes, Delete'}
                    </button>
                    <button
                      className="btn btn-secondary"
                      onClick={() => setShowDeleteConfirm(null)}
                    >
                      Cancel
                    </button>
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {showEditor && (
        <SchemaEditor
          schema={editingSchema}
          onClose={handleCloseEditor}
        />
      )}
    </div>
  );
}
