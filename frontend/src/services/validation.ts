import Ajv from 'ajv';
import addFormats from 'ajv-formats';

const ajv = new Ajv({ allErrors: true });
addFormats(ajv);

export interface ValidationResult {
  valid: boolean;
  errors?: Array<{
    field: string;
    message: string;
  }>;
}

export const validateData = (schema: any, data: any): ValidationResult => {
  const validate = ajv.compile(schema);
  const valid = validate(data);

  if (!valid && validate.errors) {
    return {
      valid: false,
      errors: validate.errors.map((error) => ({
        field: error.instancePath || error.schemaPath,
        message: error.message || 'Validation error',
      })),
    };
  }

  return { valid: true };
};

export default ajv;
