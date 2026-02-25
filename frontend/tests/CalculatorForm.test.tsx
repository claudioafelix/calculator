import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { CalculatorForm } from '../src/components/CalculatorForm';

describe('CalculatorForm', () => {
  it('when op is sqrt, hides B input', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn().mockResolvedValue(undefined);

    render(<CalculatorForm onSubmit={onSubmit} />);

    expect(screen.getByLabelText('input-b')).toBeInTheDocument();

    await user.selectOptions(screen.getByLabelText('Operation'), 'sqrt');

    expect(screen.queryByLabelText('input-b')).not.toBeInTheDocument();
    expect(screen.getByText('B is not used for sqrt.')).toBeInTheDocument();
  });

  it('when op is not sqrt and B is missing, shows validation error and does not submit', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn().mockResolvedValue(undefined);

    render(<CalculatorForm onSubmit={onSubmit} />);

    await user.type(screen.getByLabelText('input-a'), '5');
    await user.click(screen.getByRole('button', { name: /calculate/i }));

    expect(await screen.findByText('B is required and must be a valid number for this operation.')).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('shows validation error for invalid numeric input', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn().mockResolvedValue(undefined);

    render(<CalculatorForm onSubmit={onSubmit} />);

    await user.type(screen.getByLabelText('input-a'), '3');
    await user.type(screen.getByLabelText('input-b'), 'e');
    await user.click(screen.getByRole('button', { name: /calculate/i }));

    expect(await screen.findByText('B is required and must be a valid number for this operation.')).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });
});
