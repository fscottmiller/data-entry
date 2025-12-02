import { useState, useEffect } from 'react';
import { useCreateSchema, useUpdateSchema } from '../../hooks/useSchemas';
import type { Schema } from '../../types/schema';

interface SchemaEditorProps {
  schema?: Schema | null;
  onClose: () => void;
}

export default function SchemaEditor({ schema, onClose }: SchemaEditorProps) {
  const [name, setName] = useState(schema?.name || '');
  const [schemaText, setSchemaText] = useState(schema?.schema || '');
  const [error, setError] = useState<string | null>(null);

  const createSchema = useCreateSchema();
  const updateSchema = useUpdateSchema();

  useEffect(() => {
    if (schema) {
      setName(schema.name);
      setSchemaText(schema.schema);
    }
  }, [schema]);

  const validateJSON = (text: string): boolean => {
    try {
      JSON.parse(text);
      return true;
    } catch (e) {
      return false;
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    // Validate name
    if (!name.trim()) {
      setError('Name is required');
      return;
    }

    // Validate JSON
    if (!validateJSON(schemaText)) {
      setError('Schema must be valid JSON');
      return;
    }

    try {
      if (schema) {
        // Update existing schema
        await updateSchema.mutateAsync({
          id: schema.id,
          input: { name, schema: schemaText },
        });
      } else {
        // Create new schema
        await createSchema.mutateAsync({ name, schema: schemaText });
      }
      onClose();
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Failed to save schema');
    }
  };

  const formatJSON = () => {
    try {
      const parsed = JSON.parse(schemaText);
      setSchemaText(JSON.stringify(parsed, null, 2));
      setError(null);
    } catch (e) {
      setError('Invalid JSON - cannot format');
    }
  };

  const insertTemplate = () => {
    const template = {
      type: 'object',
      properties: {
        name: {
          type: 'string',
        },
      },
      required: ['name'],
    };
    setSchemaText(JSON.stringify(template, null, 2));
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>{schema ? 'Edit Schema' : 'Create Schema'}</h2>

        {error && <div className="error">{error}</div>}

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="name">Name *</label>
            <input
              id="name"
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g., Workout, Task, Recipe"
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="schema">
              JSON Schema *
              <div style={{ float: 'right', fontSize: '0.9rem' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={formatJSON}
                  style={{ marginRight: '0.5rem', padding: '0.25rem 0.5rem' }}
                >
                  Format
                </button>
                {!schema && (
                  <button
                    type="button"
                    className="btn btn-secondary"
                    onClick={insertTemplate}
                    style={{ padding: '0.25rem 0.5rem' }}
                  >
                    Insert Template
                  </button>
                )}
              </div>
            </label>
            <textarea
              id="schema"
              value={schemaText}
              onChange={(e) => setSchemaText(e.target.value)}
              placeholder='{"type":"object","properties":{"name":{"type":"string"}}}'
              required
              style={{ fontFamily: 'monospace', fontSize: '0.9rem' }}
            />
          </div>

          <div className="form-actions">
            <button
              type="button"
              className="btn btn-secondary"
              onClick={onClose}
            >
              Cancel
            </button>
            <button
              type="submit"
              className="btn"
              disabled={createSchema.isPending || updateSchema.isPending}
            >
              {createSchema.isPending || updateSchema.isPending
                ? 'Saving...'
                : 'Save'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
