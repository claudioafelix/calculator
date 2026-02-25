type Props = {
  result: number | null;
  error: string | null;
};

export function ResultPanel({ result, error }: Props) {
  return (
    <section className="card">
      <h2>Result</h2>
      {error ? <p className="error">{error}</p> : null}
      {!error && result !== null ? <p className="result">{result}</p> : null}
      {!error && result === null ? <p className="muted">Submit a calculation to see output.</p> : null}
    </section>
  );
}
