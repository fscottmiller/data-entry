import { useState } from 'react';
import FieldRenderer from './FieldRenderer';
import { isFormData, type FormValue } from '../../types/object';
import type { JSONSchema, JSONSchemaObject } from '../../types/schema';

interface NestedArrayFieldProps {
  name: string;
  schema: JSONSchemaObject;
  items: FormValue[];
  onChange: (items: FormValue[]) => void;
}

export default function NestedArrayField({
  name,
  schema,
  items,
  onChange,
}: NestedArrayFieldProps) {
  const [expandedItems, setExpandedItems] = useState<Set<number>>(new Set());

  const itemSchema: JSONSchema = Array.isArray(schema.items) ? {} : schema.items ?? { type: 'string' };
  const isOrdered = schema['x-ordered'] !== false; // Default to true

  const addItem = () => {
    const newItem = getDefaultValue(itemSchema);
    onChange([...items, newItem]);
    // Expand the new item
    setExpandedItems((prev) => new Set(prev).add(items.length));
  };

  const removeItem = (index: number) => {
    onChange(items.filter((_, i) => i !== index));
    setExpandedItems((prev) => {
      const newSet = new Set(prev);
      newSet.delete(index);
      return newSet;
    });
  };

  const updateItem = (index: number, value: FormValue) => {
    const newItems = [...items];
    newItems[index] = value;
    onChange(newItems);
  };

  const moveItem = (fromIndex: number, toIndex: number) => {
    if (toIndex < 0 || toIndex >= items.length) return;
    const newItems = [...items];
    const [movedItem] = newItems.splice(fromIndex, 1);
    newItems.splice(toIndex, 0, movedItem);
    onChange(newItems);
  };

  const toggleExpand = (index: number) => {
    setExpandedItems((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(index)) {
        newSet.delete(index);
      } else {
        newSet.add(index);
      }
      return newSet;
    });
  };

  const getDefaultValue = (schema: JSONSchema): FormValue => {
    if (typeof schema === 'boolean') return null;
    switch (schema.type) {
      case 'string':
        return '';
      case 'number':
      case 'integer':
        return 0;
      case 'boolean':
        return false;
      case 'array':
        return [];
      case 'object':
        return Object.fromEntries(Object.entries(schema.properties ?? {}).map(
          ([key, property]) => [key, getDefaultValue(property)]
        ));
      default:
        return null;
    }
  };

  const getItemLabel = (item: FormValue, index: number): string => {
    if (isFormData(item) && typeof itemSchema !== 'boolean' && itemSchema.type === 'object' && itemSchema.properties) {
      // Try to find a display field
      const displayField = Object.keys(itemSchema.properties).find(
        (key) => ['name', 'title', 'label'].includes(key.toLowerCase())
      );
      if (displayField && item[displayField]) {
        return String(item[displayField]);
      }
    }
    return `Item ${index + 1}`;
  };

  return (
    <div style={{ marginTop: '0.5rem' }}>
      {items.length === 0 ? (
        <div style={{ padding: '1rem', textAlign: 'center', color: '#888', border: '1px dashed #333', borderRadius: '4px' }}>
          No items yet. Click "Add Item" to get started.
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
          {items.map((item, index) => {
            const isExpanded = expandedItems.has(index);

            return (
              <div
                key={index}
                style={{
                  border: '1px solid #333',
                  borderRadius: '4px',
                  padding: '0.75rem',
                  backgroundColor: '#0a0a0a',
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: isExpanded ? '1rem' : 0 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    {isOrdered && (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
                        <button
                          type="button"
                          onClick={() => moveItem(index, index - 1)}
                          disabled={index === 0}
                          style={{
                            padding: '2px 6px',
                            fontSize: '0.75rem',
                            background: '#333',
                            border: 'none',
                            borderRadius: '2px',
                            color: 'white',
                            cursor: index === 0 ? 'not-allowed' : 'pointer',
                            opacity: index === 0 ? 0.5 : 1,
                          }}
                        >
                          ▲
                        </button>
                        <button
                          type="button"
                          onClick={() => moveItem(index, index + 1)}
                          disabled={index === items.length - 1}
                          style={{
                            padding: '2px 6px',
                            fontSize: '0.75rem',
                            background: '#333',
                            border: 'none',
                            borderRadius: '2px',
                            color: 'white',
                            cursor: index === items.length - 1 ? 'not-allowed' : 'pointer',
                            opacity: index === items.length - 1 ? 0.5 : 1,
                          }}
                        >
                          ▼
                        </button>
                      </div>
                    )}
                    <button
                      type="button"
                      onClick={() => toggleExpand(index)}
                      style={{
                        background: 'none',
                        border: 'none',
                        color: '#646cff',
                        cursor: 'pointer',
                        fontSize: '1rem',
                        padding: '0.25rem',
                      }}
                    >
                      {isExpanded ? '▼' : '▶'}
                    </button>
                    <span style={{ fontWeight: 'bold' }}>
                      {getItemLabel(item, index)}
                    </span>
                  </div>
                  <button
                    type="button"
                    onClick={() => removeItem(index)}
                    className="btn btn-danger"
                    style={{ padding: '0.25rem 0.5rem', fontSize: '0.875rem' }}
                  >
                    ✕
                  </button>
                </div>

                {isExpanded && (
                  <div style={{ marginTop: '0.5rem' }}>
                    <FieldRenderer
                      name={`${name}[${index}]`}
                      schema={itemSchema}
                      value={item}
                      onChange={(value) => updateItem(index, value)}
                    />
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      <button
        type="button"
        className="btn"
        onClick={addItem}
        style={{ marginTop: '0.5rem', width: '100%' }}
      >
        + Add Item
      </button>
    </div>
  );
}
