import { useState } from 'react';
import { ApiClientError, calculate } from '../api/client';
import type { CalcRequest } from '../api/types';
import { CalculatorForm } from '../components/CalculatorForm';
import { ResultPanel } from '../components/ResultPanel';

export function Home() {
  const [result, setResult] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (input: CalcRequest) => {
    setError(null);
    try {
      const response = await calculate(input);
      setResult(response.result);
    } catch (e) {
      setResult(null);
      if (e instanceof ApiClientError) {
        setError(`${e.code}: ${e.message}`);
        return;
      }
      setError('UNKNOWN_ERROR: Unexpected failure.');
    }
  };

  return (
    <main className="container">
      <h1>Calculator App</h1>
      <div className="grid">
        <CalculatorForm onSubmit={handleSubmit} />
        <ResultPanel result={result} error={error} />
      </div>
    </main>
  );
}
