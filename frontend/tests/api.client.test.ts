import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { calculate } from '../src/api/client';
import type { CalcRequest } from '../src/api/types';

describe('api client calculate', () => {
  const payload: CalcRequest = { op: 'add', a: 2, b: 3 };
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it('throws user-friendly error on network failure', async () => {
    fetchMock.mockRejectedValue(new Error('socket down'));

    await expect(calculate(payload)).rejects.toMatchObject({
      name: 'ApiClientError',
      code: 'NETWORK_ERROR',
      message: 'Unable to reach backend service.',
      status: 0
    });
  });

  it('extracts backend error code/message from non-2xx response', async () => {
    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({
          error: { code: 'DIV_BY_ZERO', message: 'division by zero', details: { b: 0 } }
        }),
        {
          status: 400,
          headers: { 'Content-Type': 'application/json' }
        }
      )
    );

    await expect(calculate(payload)).rejects.toMatchObject({
      name: 'ApiClientError',
      code: 'DIV_BY_ZERO',
      message: 'division by zero',
      status: 400,
      details: { b: 0 }
    });
  });

  it('falls back to UNKNOWN_ERROR for non-2xx response without error envelope', async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ unexpected: true }), {
        status: 500,
        headers: { 'Content-Type': 'application/json' }
      })
    );

    await expect(calculate(payload)).rejects.toMatchObject({
      name: 'ApiClientError',
      code: 'UNKNOWN_ERROR',
      message: 'Unexpected error response from server.',
      status: 500
    });
  });
});
