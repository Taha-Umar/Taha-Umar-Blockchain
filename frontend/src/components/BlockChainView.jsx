import { useState, useEffect } from 'react';
import { getBlocks } from '../api';
import './BlockChainView.css';

function formatMiningTime(ms) {
  if (ms == null || ms === 0) return 'N/A';
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)} s`;
  return `${ms} ms`;
}

export default function BlockChainView({ refreshTrigger }) {
  const [blocks, setBlocks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    loadBlocks();
  }, [refreshTrigger]);

  async function loadBlocks() {
    setLoading(true);
    setError('');
    try {
      const data = await getBlocks();
      setBlocks(data);
    } catch (err) {
      setError(err.message || 'Failed to load blockchain');
    } finally {
      setLoading(false);
    }
  }

  if (loading) return (
    <section className="blockchain-view">
      <h2>Blockchain</h2>
      <div className="blocks-loading">
        <div className="skeleton skeleton-card" />
        <div className="skeleton skeleton-card" />
        <div className="skeleton skeleton-card" />
      </div>
    </section>
  );
  if (error) return (
    <section className="blockchain-view">
      <h2>Blockchain</h2>
      <p className="error">{error}</p>
    </section>
  );

  return (
    <section className="blockchain-view">
      <h2>Blockchain</h2>
      <div className="blocks">
        {blocks.map((block, i) => (
          <div key={block.Hash || i} className={`block ${block.Index === 0 ? 'genesis' : ''}`}>
            <div className="block-header">
              Block {block.Index}
              {block.Index === 0 && <span className="genesis-badge">Genesis</span>}
            </div>
            <dl>
              <dt>Timestamp</dt>
              <dd>{block.Timestamp}</dd>
              <dt>Transactions</dt>
              <dd>{block.Transactions?.join(', ') || '-'}</dd>
              <dt>PrevHash</dt>
              <dd className="hash">{block.PrevHash}</dd>
              <dt>Hash</dt>
              <dd className="hash">{block.Hash}</dd>
              <dt>Nonce</dt>
              <dd>{block.Nonce}</dd>
              <dt>MerkleRoot</dt>
              <dd className="hash">{block.MerkleRoot}</dd>
              <dt>Mining Time</dt>
              <dd>{block.Index === 0 ? 'N/A (Genesis)' : formatMiningTime(block.MiningDurationMs)}</dd>
            </dl>
          </div>
        ))}
      </div>
    </section>
  );
}
