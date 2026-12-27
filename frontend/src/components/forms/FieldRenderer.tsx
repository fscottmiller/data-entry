import NestedArrayField from './NestedArrayField';
import { isFormData, type FormValue } from '../../types/object';
import type { JSONSchema } from '../../types/schema';

interface FieldRendererProps {
  name: string;
  schema: JSONSchema;
  value: FormValue;
  onChange: (value: FormValue) => void;
  required?: boolean;
  error?: string;
}

export default function FieldRenderer({
  name,
  schema,
  value,
  onChange,
  required = false,
  error,
}: FieldRendererProps) {
  const field = typeof schema === 'boolean' ? {} : schema;
  const { type, format } = field;
  const title = field.title || name;

  // Handle array type
  if (type === 'array') {
    return (
      <div className="form-group">
        <label>
          {title}
          {required && ' *'}
        </label>
        <NestedArrayField
          name={name}
          schema={field}
          items={Array.isArray(value) ? value : []}
          onChange={onChange}
        />
        {error && <div className="error" style={{ marginTop: '0.5rem' }}>{error}</div>}
      </div>
    );
  }

  // Handle object type (nested object)
  if (type === 'object') {
    const properties = field.properties || {};
    const objectRequired = field.required || [];
    const objectValue = isFormData(value) ? value : {};

    return (
      <div className="form-group" style={{ border: '1px solid #333', padding: '1rem', borderRadius: '4px', marginBottom: '1rem' }}>
        <label style={{ fontWeight: 'bold', marginBottom: '1rem', display: 'block' }}>
          {title}
          {required && ' *'}
        </label>
        {Object.entries(properties).map(([fieldName, fieldSchema]) => (
          <FieldRenderer
            key={fieldName}
            name={fieldName}
            schema={fieldSchema}
            value={objectValue[fieldName]}
            onChange={(fieldValue) => {
              onChange({
                ...objectValue,
                [fieldName]: fieldValue,
              });
            }}
            required={objectRequired.includes(fieldName)}
          />
        ))}
        {error && <div className="error">{error}</div>}
      </div>
    );
  }

  // Handle string type
  if (type === 'string') {
    const stringValue = typeof value === 'string' ? value : '';
    // Date input
    if (format === 'date') {
      return (
        <div className="form-group">
          <label htmlFor={name}>
            {title}
            {required && ' *'}
          </label>
          <input
            id={name}
            type="date"
            value={stringValue}
            onChange={(e) => onChange(e.target.value)}
            required={required}
          />
          {error && <div className="error">{error}</div>}
        </div>
      );
    }

    // DateTime input
    if (format === 'date-time') {
      return (
        <div className="form-group">
          <label htmlFor={name}>
            {title}
            {required && ' *'}
          </label>
          <input
            id={name}
            type="datetime-local"
            value={stringValue}
            onChange={(e) => onChange(e.target.value)}
            required={required}
          />
          {error && <div className="error">{error}</div>}
        </div>
      );
    }

    // Enum (dropdown)
    if (field.enum) {
      return (
        <div className="form-group">
          <label htmlFor={name}>
            {title}
            {required && ' *'}
          </label>
          <select
            id={name}
            value={stringValue}
            onChange={(e) => onChange(e.target.value)}
            required={required}
            style={{
              padding: '0.5rem',
              borderRadius: '4px',
              border: '1px solid #333',
              backgroundColor: '#1a1a1a',
              color: 'white',
              width: '100%',
            }}
          >
            <option value="">Select...</option>
            {field.enum.filter((option) => typeof option === 'string').map((option) => (
              <option key={option} value={option}>
                {option}
              </option>
            ))}
          </select>
          {error && <div className="error">{error}</div>}
        </div>
      );
    }

    // Regular text input
    return (
      <div className="form-group">
        <label htmlFor={name}>
          {title}
          {required && ' *'}
        </label>
        <input
          id={name}
          type="text"
          value={stringValue}
          onChange={(e) => onChange(e.target.value)}
          required={required}
          minLength={field.minLength}
          maxLength={field.maxLength}
          pattern={field.pattern}
        />
        {error && <div className="error">{error}</div>}
      </div>
    );
  }

  // Handle number/integer type
  if (type === 'number' || type === 'integer') {
    return (
      <div className="form-group">
        <label htmlFor={name}>
          {title}
          {required && ' *'}
        </label>
        <input
          id={name}
          type="number"
          value={typeof value === 'number' ? value : ''}
          onChange={(e) => {
            const val = e.target.value;
            onChange(val === '' ? undefined : type === 'integer' ? parseInt(val, 10) : parseFloat(val));
          }}
          required={required}
          min={field.minimum}
          max={field.maximum}
          step={type === 'integer' ? 1 : 'any'}
        />
        {error && <div className="error">{error}</div>}
      </div>
    );
  }

  // Handle boolean type
  if (type === 'boolean') {
    return (
      <div className="form-group">
        <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
          <input
            type="checkbox"
            checked={value === true}
            onChange={(e) => onChange(e.target.checked)}
          />
          {title}
          {required && ' *'}
        </label>
        {error && <div className="error">{error}</div>}
      </div>
    );
  }

  // Fallback for unsupported types
  return (
    <div className="form-group">
      <label>{title}</label>
      <div className="error">Unsupported field type: {Array.isArray(type) ? type.join(', ') : type}</div>
    </div>
  );
}
