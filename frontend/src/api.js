const API_BASE = 'http://localhost:8080';

export async function getBlocks() {
  const res = await fetch(`${API_BASE}/blocks`);
  if (!res.ok) throw new Error('Failed to fetch blocks');
  return res.json();
}

export async function mineBlock(data) {
  const res = await fetch(`${API_BASE}/mine`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ data }),
  });
  if (!res.ok) throw new Error('Failed to mine block');
  return res.json();
}

export async function searchBlockchain(query) {
  const res = await fetch(`${API_BASE}/search?q=${encodeURIComponent(query)}`);
  if (!res.ok) throw new Error('Failed to search');
  return res.json();
}
