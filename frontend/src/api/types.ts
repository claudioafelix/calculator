export type Operation = 'add' | 'sub' | 'mul' | 'div' | 'pow' | 'sqrt' | 'pct';

export interface CalcRequest {
  op: Operation;
  a: number;
  b?: number;
}

export interface CalcSuccessResponse {
  result: number;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  details?: unknown;
}

export interface CalcErrorResponse {
  error: ApiErrorBody;
}
