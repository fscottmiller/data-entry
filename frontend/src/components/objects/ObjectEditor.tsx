import { useState } from 'react';
import { useSchemas } from '../../hooks/useSchemas';
import { useCreateObject, useUpdateObject } from '../../hooks/useObjects';
import DynamicForm from '../forms/DynamicForm';
import { getAPIError } from '../../services/api';
import { isFormData, type DataObject, type FormData, type FormValue } from '../../types/object';
import type { JSONSchema, JSONSchemaObject } from '../../types/schema';

interface ObjectEditorProps {
  object?: DataObject | null;
  schemaId?: string;
  onClose: () => void;
}

export default function ObjectEditor({ object, schemaId, onClose }: ObjectEditorProps) {
  const { data: schemas } = useSchemas();
  const [selectedSchemaId, setSelectedSchemaId] = useState(
    object?.schema_id || schemaId || ''
  );
  const [error, setError] = useState<string | null>(null);

  const createObject = useCreateObject();
  const updateObject = useUpdateObject();

  const selectedSchema = schemas?.find((s) => s.id === selectedSchemaId);

  let parsedSchema: JSONSchemaObject | undefined;
  let initialData: FormData | undefined;

  if (selectedSchema) {
    try {
      const schema: JSONSchema = JSON.parse(selectedSchema.schema);
      if (schema === true) parsedSchema = {};
      else if (schema && typeof schema === 'object') parsedSchema = schema;
    } catch (e) {
      console.error('Failed to parse schema:', e);
    }
  }

  if (object) {
    try {
      const data: FormValue = JSON.parse(object.data);
      if (isFormData(data)) initialData = data;
    } catch (e) {
      console.error('Failed to parse object data:', e);
    }
  }

  const handleSubmit = async (data: FormData) => {
    setError(null);

    if (!selectedSchemaId) {
      setError('Please select a schema');
      return;
    }

    try {
      const dataString = JSON.stringify(data);

      if (object) {
        // Update existing object
        await updateObject.mutateAsync({
          id: object.id,
          input: {
            schema_id: selectedSchemaId,
            data: dataString,
          },
        });
      } else {
        // Create new object
        await createObject.mutateAsync({
          schema_id: selectedSchemaId,
          data: dataString,
        });
      }
      onClose();
    } catch (err) {
      const apiError = getAPIError(err);
      const errorMessage = apiError?.message || 'Failed to save object';
      const errorDetails = apiError?.details;

      if (errorDetails && errorDetails.length > 0) {
        const detailsText = errorDetails
          .map((d) => `${d.field}: ${d.message}`)
          .join('\n');
        setError(`${errorMessage}\n\n${detailsText}`);
      } else {
        setError(errorMessage);
      }
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div
        className="modal"
        onClick={(e) => e.stopPropagation()}
        style={{ maxWidth: '800px' }}
      >
        <h2>{object ? 'Edit Object' : 'Create Object'}</h2>

        {error && (
          <div className="error" style={{ whiteSpace: 'pre-wrap' }}>
            {error}
          </div>
        )}

        {!object && (
          <div className="form-group">
            <label htmlFor="schema-select">Schema *</label>
            <select
              id="schema-select"
              value={selectedSchemaId}
              onChange={(e) => setSelectedSchemaId(e.target.value)}
              required
              style={{
                padding: '0.5rem',
                borderRadius: '4px',
                border: '1px solid #333',
                backgroundColor: '#1a1a1a',
                color: 'white',
                width: '100%',
              }}
            >
              <option value="">Select a schema...</option>
              {schemas?.map((schema) => (
                <option key={schema.id} value={schema.id}>
                  {schema.name}
                </option>
              ))}
            </select>
          </div>
        )}

        {parsedSchema ? (
          <DynamicForm
            key={selectedSchemaId}
            schema={parsedSchema}
            initialData={initialData}
            onSubmit={handleSubmit}
            onCancel={onClose}
            isSubmitting={createObject.isPending || updateObject.isPending}
          />
        ) : selectedSchemaId ? (
          <div className="error">Failed to parse schema. Please check the schema definition.</div>
        ) : (
          <p style={{ color: '#888', textAlign: 'center', padding: '2rem' }}>
            Please select a schema to continue.
          </p>
        )}
      </div>
    </div>
  );
}
