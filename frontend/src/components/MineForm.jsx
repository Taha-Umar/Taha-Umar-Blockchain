import { useState } from 'react';
import { mineBlock } from '../api';
import './MineForm.css';

export default function MineForm({ onMined }) {
  const [data, setData] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  async function handleMine(e) {
    e.preventDefault();
    if (!data.trim()) return;

    setLoading(true);
    setError('');

    try {
      await mineBlock(data.trim());
      setData('');
      onMined?.();
    } catch (err) {
      setError(err.message || 'Mining failed');
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="mine-form">
      <h2>Mine a Block</h2>
      <form onSubmit={handleMine}>
        <input
          type="text"
          value={data}
          onChange={(e) => setData(e.target.value)}
          placeholder="Enter transaction data..."
          disabled={loading}
        />
        <button type="submit" disabled={loading}>
          {loading ? 'Mining...' : 'Mine'}
        </button>
      </form>
      {error && <p className="error">{error}</p>}
    </section>
  );
}
