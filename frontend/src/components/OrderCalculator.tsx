import { useState } from 'react';
import { calculate } from '../api';
import type { CalculateResponse } from '../types';

export function OrderCalculator() {
    const [orderInput, setOrderInput] = useState('');
    const [result, setResult] = useState<CalculateResponse | null>(null);
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        setError(null);

        const trimmed = orderInput.trim();
        const n = Number(trimmed);
        if (trimmed === '' || !Number.isInteger(n) || n < 0) {
            setError('Order must be a non-negative integer.');
            return;
        }

        setSubmitting(true);
        try {
            const res = await calculate(n);
            setResult(res);
        } catch (err) {
            setResult(null);
            setError(err instanceof Error ? err.message : 'Calculation failed');
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <section className="card">
            <h2>Calculate packs for order</h2>

            <form className="actions" onSubmit={handleSubmit}>
                <label htmlFor="order">Items:</label>
                <input
                    id="order"
                    type="number"
                    min={0}
                    value={orderInput}
                    onChange={(e) => setOrderInput(e.target.value)}
                    required
                />
                <button type="submit" className="primary" disabled={submitting}>
                    {submitting ? 'Calculating…' : 'Calculate'}
                </button>
            </form>

            {error && <p role="alert" className="error">{error}</p>}

            {result && (
                <>
                    <table className="sizes-table">
                        <thead>
                        <tr>
                            <th>Pack</th>
                            <th>Quantity</th>
                        </tr>
                        </thead>
                        <tbody>
                        {result.packs.map((p) => (
                            <tr key={p.size}>
                                <td>{p.size}</td>
                                <td>{p.count}</td>
                            </tr>
                        ))}
                        </tbody>
                    </table>

                    <p className="summary">
                        <strong>{result.totalPacks}</strong> packs,{' '}
                        <strong>{result.totalItems}</strong> items shipped
                        {Number(orderInput) > 0 && result.totalItems > Number(orderInput) && (
                            <> (+{result.totalItems - Number(orderInput)} over)</>
                        )}
                    </p>
                </>
            )}
        </section>
    );
}