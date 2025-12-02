# Frontend Components Documentation

## Overview

The frontend is built with React 18 and TypeScript, organized into a component-based architecture. Components are grouped by feature (schemas, objects, forms) and follow React best practices.

## Architecture

```
src/
├── components/          # React components
│   ├── schemas/        # Schema management components
│   ├── objects/        # Object management components
│   └── forms/          # Dynamic form components
├── hooks/              # Custom React hooks
├── services/           # API clients and utilities
├── types/              # TypeScript type definitions
├── App.tsx             # Main application component
└── main.tsx            # Application entry point
```

## Core Components (To Be Implemented)

### Schema Components

#### SchemaList

**Purpose**: Display all schemas with create/edit/delete actions.

**Location**: `src/components/schemas/SchemaList.tsx`

**Props**: None (uses React Query hooks)

**Features**:
- List all schemas
- Search/filter schemas
- Create new schema button
- Edit/delete actions per schema
- Empty state when no schemas

**State Management**:
```typescript
const { data: schemas, isLoading, error } = useSchemas();
const createSchema = useCreateSchema();
const deleteSchema = useDeleteSchema();
```

**UI Structure**:
```
┌─────────────────────────────────────────┐
│  Schemas                    [+ New]     │
├─────────────────────────────────────────┤
│  ┌───────────────────────────────────┐  │
│  │ Workout                           │  │
│  │ Created: 2025-11-25               │  │
│  │ [View] [Edit] [Delete]            │  │
│  └───────────────────────────────────┘  │
│  ┌───────────────────────────────────┐  │
│  │ Exercise                          │  │
│  │ Created: 2025-11-24               │  │
│  │ [View] [Edit] [Delete]            │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
```

**Interactions**:
1. **New**: Opens SchemaEditor modal
2. **View**: Shows schema JSON (read-only)
3. **Edit**: Opens SchemaEditor modal with existing data
4. **Delete**: Confirms, then deletes (or shows error if objects exist)

#### SchemaEditor

**Purpose**: Create/edit JSON Schema definitions.

**Location**: `src/components/schemas/SchemaEditor.tsx`

**Props**:
```typescript
interface SchemaEditorProps {
  schemaId?: string;      // If editing existing
  onClose: () => void;    // Close callback
  onSave?: () => void;    // Success callback
}
```

**Features**:
- JSON editor for schema definition
- Syntax validation
- Preview mode
- Save/cancel actions

**UI Structure**:
```
┌────────────────────────────────────────┐
│  Create Schema                    [✕]  │
├────────────────────────────────────────┤
│  Name: [________________]              │
│                                        │
│  Schema (JSON):                        │
│  ┌──────────────────────────────────┐ │
│  │ {                                │ │
│  │   "type": "object",              │ │
│  │   "properties": {                │ │
│  │     "name": {                    │ │
│  │       "type": "string"           │ │
│  │     }                            │ │
│  │   }                              │ │
│  │ }                                │ │
│  └──────────────────────────────────┘ │
│                                        │
│  [Cancel]                      [Save]  │
└────────────────────────────────────────┘
```

**Validation**:
- Name is required
- Schema must be valid JSON
- Schema must be valid JSON Schema (basic check)

#### SchemaViewer

**Purpose**: Display schema details and associated objects.

**Location**: `src/components/schemas/SchemaViewer.tsx`

**Props**:
```typescript
interface SchemaViewerProps {
  schemaId: string;
}
```

**Features**:
- Display schema metadata (name, created date, version)
- Show formatted JSON Schema
- List objects using this schema
- Link to create new object with this schema

### Object Components

#### ObjectList

**Purpose**: Display all objects or objects for a specific schema.

**Location**: `src/components/objects/ObjectList.tsx`

**Props**:
```typescript
interface ObjectListProps {
  schemaId?: string;  // Optional filter by schema
}
```

**Features**:
- List objects (all or filtered by schema)
- Schema filter dropdown
- Create new object button
- Edit/delete actions per object
- Display object data preview
- Empty state

**State Management**:
```typescript
const { data: objects, isLoading } = useObjects(schemaId);
const { data: schemas } = useSchemas();  // For filter dropdown
const deleteObject = useDeleteObject();
```

**UI Structure**:
```
┌─────────────────────────────────────────┐
│  Objects                        [+ New]  │
│  Filter: [All Schemas ▼]                │
├─────────────────────────────────────────┤
│  ┌───────────────────────────────────┐  │
│  │ Workout: Monday Workout           │  │
│  │ Date: 2025-11-25                  │  │
│  │ Sets: 3 sets                      │  │
│  │ [View] [Edit] [Delete]            │  │
│  └───────────────────────────────────┘  │
│  ┌───────────────────────────────────┐  │
│  │ Workout: Wednesday Workout        │  │
│  │ Date: 2025-11-27                  │  │
│  │ Sets: 4 sets                      │  │
│  │ [View] [Edit] [Delete]            │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
```

#### ObjectEditor

**Purpose**: Create/edit objects with dynamic form generation.

**Location**: `src/components/objects/ObjectEditor.tsx`

**Props**:
```typescript
interface ObjectEditorProps {
  objectId?: string;      // If editing
  schemaId?: string;      // Pre-select schema (if creating)
  onClose: () => void;
  onSave?: () => void;
}
```

**Features**:
- Schema selector (if creating)
- Dynamic form based on schema
- Real-time validation
- Support for nested objects/arrays
- Save/cancel actions
- Dirty state warning

**UI Structure**:
```
┌────────────────────────────────────────┐
│  Create Object                    [✕]  │
├────────────────────────────────────────┤
│  Schema: [Workout          ▼]          │
│                                        │
│  Name: [Monday Workout_____________]   │
│                                        │
│  Date: [2025-11-25_____]              │
│                                        │
│  Sets:                                 │
│  ┌──────────────────────────────────┐ │
│  │ Set 1                            │ │
│  │ Reps: [10]  Weight: [135]   [✕]  │ │
│  └──────────────────────────────────┘ │
│  [+ Add Set]                           │
│                                        │
│  [Cancel]                      [Save]  │
└────────────────────────────────────────┘
```

**Component Tree**:
```
ObjectEditor
  └─ DynamicForm
      ├─ FieldRenderer (for each property)
      │   ├─ StringField
      │   ├─ NumberField
      │   ├─ DateField
      │   ├─ BooleanField
      │   ├─ NestedArrayField
      │   └─ ReferenceField
      └─ ValidationErrors
```

#### ObjectViewer

**Purpose**: Display object details (read-only).

**Location**: `src/components/objects/ObjectViewer.tsx`

**Props**:
```typescript
interface ObjectViewerProps {
  objectId: string;
}
```

**Features**:
- Display all object data
- Show schema information
- Show references to this object
- Edit/delete actions
- Created/updated timestamps

### Form Components

#### DynamicForm

**Purpose**: Generate form from JSON Schema dynamically.

**Location**: `src/components/forms/DynamicForm.tsx`

**Props**:
```typescript
interface DynamicFormProps {
  schema: ParsedSchema;
  initialData?: any;
  onSubmit: (data: any) => void;
  onCancel?: () => void;
}
```

**Features**:
- Recursively render form fields from JSON Schema
- Support all JSON Schema types
- Nested object support
- Array field support
- Validation integration

**Logic**:
```typescript
// Pseudo-code
function DynamicForm({ schema, initialData }) {
  const { register, handleSubmit } = useForm();

  return (
    <form onSubmit={handleSubmit(onSubmit)}>
      {Object.entries(schema.properties).map(([key, fieldSchema]) => (
        <FieldRenderer
          key={key}
          name={key}
          schema={fieldSchema}
          required={schema.required?.includes(key)}
        />
      ))}
    </form>
  );
}
```

#### FieldRenderer

**Purpose**: Render appropriate input based on JSON Schema field type.

**Location**: `src/components/forms/FieldRenderer.tsx`

**Props**:
```typescript
interface FieldRendererProps {
  name: string;
  schema: any;
  required?: boolean;
  value?: any;
  onChange?: (value: any) => void;
}
```

**Type Mapping**:

| JSON Schema Type | Component |
|------------------|-----------|
| `string` | `<input type="text">` |
| `string` (format: date) | `<input type="date">` |
| `string` (format: date-time) | `<input type="datetime-local">` |
| `string` (x-ref) | `<ReferenceField>` (dropdown) |
| `number` | `<input type="number">` |
| `integer` | `<input type="number" step="1">` |
| `boolean` | `<input type="checkbox">` |
| `array` | `<NestedArrayField>` |
| `object` | Recursive `<DynamicForm>` |

**Custom Extensions**:
```typescript
// x-ref: Reference to another schema
{
  "type": "string",
  "x-ref": "Exercise",
  "x-display-field": "name"
}
// Renders as dropdown of Exercise objects

// x-ordered: Array ordering
{
  "type": "array",
  "x-ordered": true  // Show drag handles
}
```

#### NestedArrayField

**Purpose**: Handle array fields with add/remove/reorder capabilities.

**Location**: `src/components/forms/NestedArrayField.tsx`

**Props**:
```typescript
interface NestedArrayFieldProps {
  name: string;
  schema: any;         // Array schema
  items: any[];
  onChange: (items: any[]) => void;
}
```

**Features**:
- Display array items
- Add new item button
- Delete item button per entry
- Drag-and-drop reordering (if x-ordered: true)
- Inline editing
- Support nested objects within array

**UI Structure**:
```
Sets:
┌────────────────────────────────────┐
│ ≡ Set 1                        [✕] │
│   Reps: [10]  Weight: [135]        │
└────────────────────────────────────┘
┌────────────────────────────────────┐
│ ≡ Set 2                        [✕] │
│   Reps: [8]   Weight: [155]        │
└────────────────────────────────────┘
[+ Add Set]
```

**Implementation**:
```typescript
import { useSortable } from '@dnd-kit/sortable';

function NestedArrayField({ items, onChange }) {
  const addItem = () => {
    onChange([...items, createEmptyItem()]);
  };

  const removeItem = (index) => {
    onChange(items.filter((_, i) => i !== index));
  };

  const reorderItems = (oldIndex, newIndex) => {
    const newItems = arrayMove(items, oldIndex, newIndex);
    onChange(newItems);
  };

  return (
    <div>
      {items.map((item, index) => (
        <SortableItem
          key={index}
          index={index}
          item={item}
          onRemove={() => removeItem(index)}
          onChange={(newItem) => {
            const newItems = [...items];
            newItems[index] = newItem;
            onChange(newItems);
          }}
        />
      ))}
      <button onClick={addItem}>+ Add</button>
    </div>
  );
}
```

#### ReferenceField

**Purpose**: Dropdown for selecting referenced objects.

**Location**: `src/components/forms/ReferenceField.tsx`

**Props**:
```typescript
interface ReferenceFieldProps {
  name: string;
  schemaName: string;     // Referenced schema (from x-ref)
  displayField: string;   // Field to display (from x-display-field)
  value?: string | string[];  // Selected ID(s)
  multiple?: boolean;     // Many-to-many vs one-to-one
  onChange: (value: string | string[]) => void;
}
```

**Features**:
- Fetch objects of referenced schema
- Searchable dropdown
- Display specified field (name, title, etc.)
- Support single select (one-to-one) and multi-select (many-to-many)

**Implementation**:
```typescript
function ReferenceField({ schemaName, displayField, value, onChange }) {
  const { data: schema } = useSchemaByName(schemaName);
  const { data: objects } = useObjects(schema?.id);

  const options = objects?.map(obj => {
    const data = JSON.parse(obj.data);
    return {
      value: obj.id,
      label: data[displayField] || obj.id
    };
  });

  return <Select options={options} value={value} onChange={onChange} />;
}
```

## Hooks

### useSchemas

**Purpose**: Fetch and manage schemas.

**Location**: `src/hooks/useSchemas.ts`

**Exports**:
```typescript
// Query hooks
useSchemas() // List all
useSchema(id) // Get one

// Mutation hooks
useCreateSchema()
useUpdateSchema()
useDeleteSchema()

// Related
useSchemaObjects(schemaId)
```

### useObjects

**Purpose**: Fetch and manage objects.

**Location**: `src/hooks/useObjects.ts`

**Exports**:
```typescript
// Query hooks
useObjects(schemaId?) // List all or filtered
useObject(id) // Get one
useObjectReferences(id) // Get references

// Mutation hooks
useCreateObject()
useUpdateObject()
useDeleteObject()
```

### useValidation (Future)

**Purpose**: Client-side JSON Schema validation.

**Location**: `src/hooks/useValidation.ts`

**Usage**:
```typescript
const { validate, errors } = useValidation(schema);

const isValid = validate(data);
if (!isValid) {
  console.log(errors); // Field-level errors
}
```

## Services

### API Client

**Location**: `src/services/api.ts`

**Exports**:
```typescript
// Axios instance
export default api;

// Grouped APIs
export const schemaAPI = { list, get, create, update, delete };
export const objectAPI = { list, get, create, update, delete };
export const validationAPI = { validate };
export const importExportAPI = { exportData, importData, exportDB, importDB };
```

### Validation Service

**Location**: `src/services/validation.ts`

**Exports**:
```typescript
// AJV instance
export default ajv;

// Validate function
export function validateData(schema, data): ValidationResult;
```

## Styling Approach

### CSS Organization

**Location**: `src/App.css`

**Classes**:
- `.app`: Main container
- `.nav`: Navigation bar
- `.main`: Content area
- `.btn`, `.btn-secondary`, `.btn-danger`: Button styles
- `.card`: Card container for list items
- `.form-group`: Form field wrapper
- `.modal-overlay`, `.modal`: Modal components

### Theme

- Dark theme by default
- Colors: `#1a1a1a` (background), `#646cff` (primary), `#d32f2f` (danger)
- Responsive breakpoints (future)

## State Management

### Server State (React Query)

- All API data managed by React Query
- Automatic caching and background refetching
- Optimistic updates for mutations

### UI State (React State)

- Form inputs: React Hook Form
- Modals: Local state (useState)
- Filters: URL params (future)

### No Global State Library

- No Redux, Zustand, or similar
- React Query + local state is sufficient

## Error Handling

### API Errors

**Pattern**:
```typescript
const mutation = useCreateObject();

const handleSubmit = async (data) => {
  try {
    await mutation.mutateAsync(data);
    // Success
  } catch (error) {
    if (error.response?.data?.error) {
      // Display error.message
      // Display error.details (field errors)
    }
  }
};
```

### Validation Errors

**Display**:
```typescript
<form onSubmit={handleSubmit}>
  {validationErrors.map(err => (
    <div className="error" key={err.field}>
      {err.field}: {err.message}
    </div>
  ))}
</form>
```

### Error Boundaries (Future)

Wrap components to catch React errors:
```typescript
<ErrorBoundary fallback={<ErrorFallback />}>
  <App />
</ErrorBoundary>
```

## Performance Considerations

### Optimization Strategies

1. **React.memo** for expensive components
2. **useMemo/useCallback** for expensive computations
3. **Code splitting** with React.lazy
4. **Virtual scrolling** for large lists (react-window)
5. **Debounce** search inputs

### Current Performance

- Fast for small to medium datasets (< 1000 objects)
- Dynamic form generation may be slow for deeply nested schemas
- No pagination yet (future enhancement)

## Testing Strategy (Future)

### Unit Tests

```typescript
// Component test
test('SchemaList displays schemas', () => {
  render(<SchemaList />);
  expect(screen.getByText('Workout')).toBeInTheDocument();
});

// Hook test
test('useSchemas fetches schemas', async () => {
  const { result } = renderHook(() => useSchemas());
  await waitFor(() => expect(result.current.data).toBeDefined());
});
```

### Integration Tests

```typescript
test('User can create a schema', async () => {
  render(<App />);
  fireEvent.click(screen.getByText('+ New'));
  fireEvent.change(screen.getByLabelText('Name'), { target: { value: 'Task' } });
  fireEvent.click(screen.getByText('Save'));
  await waitFor(() => expect(screen.getByText('Task')).toBeInTheDocument());
});
```

### E2E Tests

```typescript
// Playwright/Cypress
test('Complete workflow: create schema and object', async () => {
  await page.goto('http://localhost:5173');
  await page.click('text=+ New');
  // ... continue workflow
});
```

## Accessibility

### Requirements

- Semantic HTML
- Keyboard navigation
- ARIA labels
- Focus management
- Screen reader support

### Implementation

```typescript
// Example: Accessible modal
<div
  role="dialog"
  aria-labelledby="modal-title"
  aria-modal="true"
>
  <h2 id="modal-title">Create Schema</h2>
  {/* content */}
</div>
```

## Future Enhancements

1. **Toast Notifications**: Success/error messages
2. **Loading Skeletons**: Better loading UX
3. **Pagination**: For large datasets
4. **Search**: Full-text search across objects
5. **Bulk Operations**: Select multiple, batch delete
6. **Undo/Redo**: For object edits
7. **Dark/Light Theme Toggle**: User preference
8. **Keyboard Shortcuts**: Power user features
9. **Export UI**: Download objects as CSV/Excel
10. **Visualization**: Charts/graphs for data

## Component Checklist

### Priority 1 (MVP)
- [ ] SchemaList
- [ ] SchemaEditor
- [ ] ObjectList
- [ ] ObjectEditor
- [ ] DynamicForm
- [ ] FieldRenderer
- [ ] NestedArrayField

### Priority 2
- [ ] SchemaViewer
- [ ] ObjectViewer
- [ ] ReferenceField
- [ ] Validation display
- [ ] Error boundaries

### Priority 3
- [ ] Import/Export UI
- [ ] Search/filter
- [ ] Pagination
- [ ] Bulk operations
