import { useEffect, useState } from 'react';
import { getPackSizes, updatePackSizes } from '../api';

export function PackSizeManager() {
    const [rows, setRows] = useState<string[]>([]);
    const [loading, setLoading] = useState(true);
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [savedAt, setSavedAt] = useState<number | null>(null);

    useEffect(() => {
        getPackSizes()
            .then((res) => setRows(res.sizes.map(String)))
            .catch((err) =>
                setError(err instanceof Error ? err.message : 'Failed to load'),
            )
            .finally(() => setLoading(false));
    }, []);

    function updateRow(index: number, value: string) {
        setRows((prev) => prev.map((r, i) => (i === index ? value : r)));
        setSavedAt(null);
    }

    function addRow() {
        setRows((prev) => [...prev, '']);
        setSavedAt(null);
    }

    function removeRow(index: number) {
        setRows((prev) => prev.filter((_, i) => i !== index));
        setSavedAt(null);
    }

    async function handleSubmit() {
        setError(null);
        setSavedAt(null);

        const parsed: number[] = [];
        for (const r of rows) {
            const trimmed = r.trim();
            const n = Number(trimmed);
            if (trimmed === '' || !Number.isInteger(n) || n <= 0) {
                setError('All sizes must be positive integers.');
                return;
            }
            parsed.push(n);
        }

        setSubmitting(true);
        try {
            const res = await updatePackSizes(parsed);
            setRows(res.sizes.map(String));
            setSavedAt(Date.now());
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Submission failed');
        } finally {
            setSubmitting(false);
        }
    }

    if (loading) return <section className="card"><p>Loading pack sizes…</p></section>;

    return (
        <section className="card">
            <h2>Pack Sizes</h2>
            <table className="sizes-table">
                <thead>
                <tr>
                    <th>Size</th>
                    <th aria-label="Actions" />
                </tr>
                </thead>
                <tbody>
                {rows.map((row, i) => (
                    <tr key={i}>
                        <td>
                            <input
                                type="number"
                                min={1}
                                value={row}
                                onChange={(e) => updateRow(i, e.target.value)}
                                aria-label={`Pack size ${i + 1}`}
                            />
                        </td>
                        <td>
                            <button
                                type="button"
                                className="icon-button"
                                onClick={() => removeRow(i)}
                                aria-label={`Remove row ${i + 1}`}
                            >
                                ×
                            </button>
                        </td>
                    </tr>
                ))}
                </tbody>
            </table>

            <div className="actions">
                <button type="button" onClick={addRow}>
                    + Add size
                </button>
                <button
                    type="button"
                    className="primary"
                    onClick={handleSubmit}
                    disabled={submitting || rows.length === 0}
                >
                    {submitting ? 'Submitting…' : 'Submit pack sizes change'}
                </button>
            </div>

            {error && <p role="alert" className="error">{error}</p>}
            {savedAt && <p className="success">Saved.</p>}
        </section>
    );
}