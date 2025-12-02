export interface APIResponse<T> {
  success: boolean;
  data: T;
  error: APIError | null;
  timestamp: string;
}

export interface APIError {
  code: string;
  message: string;
  details?: ValidationError[];
}

export interface ValidationError {
  field: string;
  message: string;
}
