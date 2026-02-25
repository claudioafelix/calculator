import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Home } from '../src/pages/Home';

describe('Home page', () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it('renders CalculatorForm and ResultPanel', () => {
    render(<Home />);

    expect(screen.getByRole('heading', { name: 'Calculator App' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Calculator' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Result' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /calculate/i })).toBeInTheDocument();
    expect(screen.getByText('Submit a calculation to see output.')).toBeInTheDocument();
  });

  it('happy path: add 2 + 3 shows 5', async () => {
    const user = userEvent.setup();

    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ result: 5 }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' }
      })
    );

    render(<Home />);

    await user.type(screen.getByLabelText('input-a'), '2');
    await user.type(screen.getByLabelText('input-b'), '3');
    await user.click(screen.getByRole('button', { name: /calculate/i }));

    expect(fetchMock).toHaveBeenCalledWith('/api/v1/calc', expect.any(Object));
    expect(await screen.findByText('5')).toBeInTheDocument();
  });

  it('error path: div by zero shows DIV_BY_ZERO', async () => {
    const user = userEvent.setup();

    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({
          error: { code: 'DIV_BY_ZERO', message: 'division by zero' }
        }),
        {
          status: 400,
          headers: { 'Content-Type': 'application/json' }
        }
      )
    );

    render(<Home />);

    await user.selectOptions(screen.getByLabelText('Operation'), 'div');
    await user.type(screen.getByLabelText('input-a'), '1');
    await user.type(screen.getByLabelText('input-b'), '0');
    await user.click(screen.getByRole('button', { name: /calculate/i }));

    expect(await screen.findByText(/DIV_BY_ZERO: division by zero/i)).toBeInTheDocument();
  });
});
