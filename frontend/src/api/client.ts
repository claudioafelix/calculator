import type { CalcErrorResponse, CalcRequest, CalcSuccessResponse } from './types';

export class ApiClientError extends Error {
  code: string;
  details?: unknown;
  status: number;

  constructor(code: string, message: string, status: number, details?: unknown) {
    super(message);
    this.name = 'ApiClientError';
    this.code = code;
    this.status = status;
    this.details = details;
  }
}

export async function calculate(payload: CalcRequest): Promise<CalcSuccessResponse> {
  let response: Response;

  try {
    response = await fetch('/api/v1/calc', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
  } catch {
    throw new ApiClientError('NETWORK_ERROR', 'Unable to reach backend service.', 0);
  }

  const body = (await response.json()) as CalcSuccessResponse | CalcErrorResponse;

  if (!response.ok) {
    if ('error' in body) {
      throw new ApiClientError(body.error.code, body.error.message, response.status, body.error.details);
    }
    throw new ApiClientError('UNKNOWN_ERROR', 'Unexpected error response from server.', response.status);
  }

  return body as CalcSuccessResponse;
}
