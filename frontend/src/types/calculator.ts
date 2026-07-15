export interface CalculateRequest {
  operation: string;
  a: number;
  b: number;
}

export interface CalculateResponse {
  result: number;
}

export interface ErrorResponse {
  error: string;
}







