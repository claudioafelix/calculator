import { FormEvent, useState } from 'react';
import type { CalcRequest, Operation } from '../api/types';

const OPS: Operation[] = ['add', 'sub', 'mul', 'div', 'pow', 'sqrt', 'pct'];

type Props = {
  onSubmit: (input: CalcRequest) => Promise<void>;
};

export function CalculatorForm({ onSubmit }: Props) {
  const [op, setOp] = useState<Operation>('add');
  const [a, setA] = useState('');
  const [b, setB] = useState('');
  const [localError, setLocalError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setLocalError(null);

    const parsedA = Number(a);
    if (a.trim() === '' || Number.isNaN(parsedA)) {
      setLocalError('A is required and must be a valid number.');
      return;
    }

    if (op === 'sqrt') {
      await onSubmit({ op, a: parsedA });
      return;
    }

    const parsedB = Number(b);
    if (b.trim() === '' || Number.isNaN(parsedB)) {
      setLocalError('B is required and must be a valid number for this operation.');
      return;
    }

    await onSubmit({ op, a: parsedA, b: parsedB });
  };

  const handleOpChange = (nextOp: Operation) => {
    setOp(nextOp);
    setLocalError(null);
    if (nextOp === 'sqrt') {
      setB('');
    }
  };

  return (
    <form className="card" onSubmit={handleSubmit}>
      <h2>Calculator</h2>

      <label htmlFor="op-select">Operation</label>
      <select id="op-select" value={op} onChange={(e) => handleOpChange(e.target.value as Operation)}>
        {OPS.map((value) => (
          <option key={value} value={value}>
            {value}
          </option>
        ))}
      </select>

      <label htmlFor="input-a">A</label>
      <input
        id="input-a"
        aria-label="input-a"
        type="number"
        value={a}
        onChange={(e) => setA(e.target.value)}
        placeholder="Enter A"
      />

      {op !== 'sqrt' ? (
        <>
          <label htmlFor="input-b">B</label>
          <input
            id="input-b"
            aria-label="input-b"
            type="number"
            value={b}
            onChange={(e) => setB(e.target.value)}
            placeholder="Enter B"
          />
        </>
      ) : (
        <p className="muted">B is not used for sqrt.</p>
      )}

      <button type="submit">Calculate</button>
      {localError ? <p className="error">{localError}</p> : null}
    </form>
  );
}
