# Frontend components

The UI uses React and TypeScript. `frontend/src/App.tsx` provides TanStack Query and routes to:

| Route | Component | Purpose |
| --- | --- | --- |
| `/` | `SchemaList` | List schemas, open `SchemaEditor`, or delete a schema |
| `/objects` | `ObjectList` | List objects and optionally filter by schema |
| `/objects/:schemaId` | `ObjectList` | Open the object list with a schema selected |

`SchemaEditor` edits the name and JSON Schema text. It can insert a basic template and format the JSON. `ObjectEditor` selects the schema for new records and renders `DynamicForm` with the parsed schema and existing record data when editing.

## Generated forms

`DynamicForm` renders top-level `properties`, tracks form state, and checks required fields. `FieldRenderer` supports:

- Strings, including `date` and `date-time` inputs and dropdowns for string `enum` values.
- Numbers, integers, and booleans.
- Nested objects and arrays. `NestedArrayField` supports adding, removing and expanding items, as well as reordering by default. Set `"x-ordered": false` on an array to hide its reorder buttons.

The UI supports a subset of JSON Schema. The backend validates the full document on create or update and returns field errors; the object editor shows these on failed saves. There is no object-reference dropdown or import/export UI.

## Data fetching

`useSchemas` and `useObjects` expose list queries; their companion mutation hooks invalidate affected queries after changes. `services/api.ts` contains the Axios client and reads error messages from the API envelope. Form and modal state stay in their components.
