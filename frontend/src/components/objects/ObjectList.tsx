import { useState } from 'react';
import { useParams } from 'react-router-dom';
import { useObjects, useDeleteObject } from '../../hooks/useObjects';
import { useSchemas } from '../../hooks/useSchemas';
import ObjectEditor from './ObjectEditor';
import { getAPIError } from '../../services/api';
import { isFormData, type DataObject, type FormValue } from '../../types/object';

export default function ObjectList() {
  const { schemaId } = useParams<{ schemaId?: string }>();
  const [selectedSchemaId, setSelectedSchemaId] = useState<string>(schemaId || '');
  const { data: objects, isLoading, error } = useObjects(selectedSchemaId || undefined);
  const { data: schemas } = useSchemas();
  const deleteObject = useDeleteObject();
  const [showEditor, setShowEditor] = useState(false);
  const [editingObject, setEditingObject] = useState<DataObject | null>(null);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState<string | null>(null);

  const handleEdit = (object: DataObject) => {
    setEditingObject(object);
    setShowEditor(true);
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteObject.mutateAsync(id);
      setShowDeleteConfirm(null);
    } catch (error) {
      alert(getAPIError(error)?.message || 'Failed to delete object');
    }
  };

  const handleCloseEditor = () => {
    setShowEditor(false);
    setEditingObject(null);
  };

  const getSchemaName = (schemaId: string) => {
    const schema = schemas?.find((s) => s.id === schemaId);
    return schema?.name || 'Unknown';
  };

  const getObjectPreview = (object: DataObject) => {
    try {
      const data: FormValue = JSON.parse(object.data);
      if (!isFormData(data)) return object.id;
      // Try to find a display field (name, title, etc.)
      const displayField = data.name || data.title || data.label || object.id;
      return String(displayField);
    } catch {
      return object.id;
    }
  };

  if (isLoading) {
    return <div className="loading">Loading objects...</div>;
  }

  if (error) {
    return <div className="error">Error loading objects: {(error as Error).message}</div>;
  }

  return (
    <div>
      <div className="page-header">
        <h2>Objects</h2>
        <button className="btn" onClick={() => setShowEditor(true)}>
          + New Object
        </button>
      </div>

      {schemas && schemas.length > 0 && (
        <div className="form-group" style={{ marginBottom: '2rem' }}>
          <label htmlFor="schema-filter">Filter by Schema:</label>
          <select
            id="schema-filter"
            value={selectedSchemaId}
            onChange={(e) => setSelectedSchemaId(e.target.value)}
            style={{ padding: '0.5rem', borderRadius: '4px', border: '1px solid #333', backgroundColor: '#1a1a1a', color: 'white' }}
          >
            <option value="">All Schemas</option>
            {schemas.map((schema) => (
              <option key={schema.id} value={schema.id}>
                {schema.name}
              </option>
            ))}
          </select>
        </div>
      )}

      {!objects || objects.length === 0 ? (
        <div className="empty-state">
          <p>
            {selectedSchemaId
              ? 'No objects for this schema yet.'
              : 'No objects yet. Create your first object to get started!'}
          </p>
          {!schemas || schemas.length === 0 ? (
            <p>
              <small>You need to create a schema first before adding objects.</small>
            </p>
          ) : null}
        </div>
      ) : (
        <div className="list">
          {objects.map((object) => (
            <div key={object.id} className="card">
              <h3>
                {getSchemaName(object.schema_id)}: {getObjectPreview(object)}
              </h3>
              <p>
                <small>
                  Created: {new Date(object.created_at).toLocaleDateString()}
                  {' • '}
                  Version: {object.version}
                </small>
              </p>

              <details style={{ marginTop: '1rem' }}>
                <summary style={{ cursor: 'pointer', color: '#646cff' }}>
                  View Data
                </summary>
                <pre
                  style={{
                    marginTop: '0.5rem',
                    padding: '1rem',
                    background: '#0a0a0a',
                    borderRadius: '4px',
                    overflow: 'auto',
                    fontSize: '0.85rem',
                  }}
                >
                  {JSON.stringify(JSON.parse(object.data), null, 2)}
                </pre>
              </details>

              <div className="card-actions">
                <button
                  className="btn btn-secondary"
                  onClick={() => handleEdit(object)}
                >
                  Edit
                </button>
                <button
                  className="btn btn-danger"
                  onClick={() => setShowDeleteConfirm(object.id)}
                >
                  Delete
                </button>
              </div>

              {showDeleteConfirm === object.id && (
                <div style={{ marginTop: '1rem', padding: '1rem', background: '#333', borderRadius: '4px' }}>
                  <p>Are you sure you want to delete this object?</p>
                  <div style={{ display: 'flex', gap: '0.5rem' }}>
                    <button
                      className="btn btn-danger"
                      onClick={() => handleDelete(object.id)}
                      disabled={deleteObject.isPending}
                    >
                      {deleteObject.isPending ? 'Deleting...' : 'Yes, Delete'}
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
        <ObjectEditor
          object={editingObject}
          schemaId={selectedSchemaId || undefined}
          onClose={handleCloseEditor}
        />
      )}
    </div>
  );
}
