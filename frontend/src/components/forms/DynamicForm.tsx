import { useState, useEffect } from 'react';
import FieldRenderer from './FieldRenderer';
import type { ParsedSchema } from '../../types/schema';

interface DynamicFormProps {
  schema: ParsedSchema;
  initialData?: any;
  onSubmit: (data: any) => void;
  onCancel?: () => void;
  isSubmitting?: boolean;
}

export default function DynamicForm({
  schema,
  initialData,
  onSubmit,
  onCancel,
  isSubmitting = false,
}: DynamicFormProps) {
  const [formData, setFormData] = useState<any>(initialData || {});
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    if (initialData) {
      setFormData(initialData);
    }
  }, [initialData]);

  const handleFieldChange = (fieldName: string, value: any) => {
    setFormData((prev: any) => ({
      ...prev,
      [fieldName]: value,
    }));
    // Clear error for this field
    if (errors[fieldName]) {
      setErrors((prev) => {
        const newErrors = { ...prev };
        delete newErrors[fieldName];
        return newErrors;
      });
    }
  };

  const validate = (): boolean => {
    const newErrors: Record<string, string> = {};
    const required = schema.required || [];

    required.forEach((fieldName) => {
      const value = formData[fieldName];
      if (value === undefined || value === null || value === '') {
        newErrors[fieldName] = 'This field is required';
      }
    });

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!validate()) {
      return;
    }

    onSubmit(formData);
  };

  const properties = schema.properties || {};
  const required = schema.required || [];

  return (
    <form onSubmit={handleSubmit}>
      {Object.entries(properties).map(([fieldName, fieldSchema]) => (
        <div key={fieldName}>
          <FieldRenderer
            name={fieldName}
            schema={fieldSchema}
            value={formData[fieldName]}
            onChange={(value) => handleFieldChange(fieldName, value)}
            required={required.includes(fieldName)}
            error={errors[fieldName]}
          />
        </div>
      ))}

      {Object.keys(errors).length > 0 && (
        <div className="error" style={{ marginTop: '1rem' }}>
          Please fix the errors above before submitting.
        </div>
      )}

      <div className="form-actions">
        {onCancel && (
          <button
            type="button"
            className="btn btn-secondary"
            onClick={onCancel}
            disabled={isSubmitting}
          >
            Cancel
          </button>
        )}
        <button type="submit" className="btn" disabled={isSubmitting}>
          {isSubmitting ? 'Saving...' : 'Save'}
        </button>
      </div>
    </form>
  );
}
