# Taha Umar Blockchain

A full-stack blockchain demo with a Go backend and React frontend. You can mine blocks, view the chain, and search transactions.

## What It Does

- **Blockchain**: Chain of blocks with index, timestamp, transactions, previous hash, and SHA-256 hash.
- **Proof of Work**: Mining requires finding a nonce so the block hash has a set number of leading zeros (difficulty).
- **Merkle tree**: Transaction data is hashed via a Merkle tree; the Merkle root is stored in each block.
- **REST API**: Get the chain, mine a block with custom data, and search the blockchain.

## Dynamic Time Complexity

Mining **difficulty is set dynamically** so that each block takes about the same time to mine.

- **Target block time**: 5 seconds per block.
- **How it works**: After each mined block, the server measures how long mining took. If it was faster than 5 seconds, difficulty (number of leading zeros) is increased; if it was slower, difficulty is decreased. This keeps mining time roughly constant as hardware or load changes.
- **Bounds**: Difficulty stays between 1 and 6 leading zeros. Within that range, the system self-adjusts to stay near the target time.

So the “time complexity” of mining is **dynamically tuned** to maintain a consistent block time instead of a fixed difficulty level.

## Project Structure

```
Blockchain/
├── backend/          # Go API and blockchain logic
│   ├── main.go       # Entry point, genesis block, server
│   ├── blockchain.go # Block struct, mining, validation
│   ├── api.go        # HTTP handlers (blocks, mine, search)
│   └── merkle.go     # Merkle tree for transactions
├── frontend/         # React + Vite UI
│   └── src/          # Components (MineForm, BlockChainView, Search)
└── README.md
```

## How to Run

**Backend (Go)**

```bash
cd backend
go run .
```

Server runs at `http://localhost:8080` (or set `PORT`).

**Frontend (React/Vite)**

```bash
cd frontend
npm install
npm run dev
```

Then open the URL shown in the terminal (e.g. `http://localhost:5173`).

**API**

- `GET /blocks` — full blockchain
- `POST /mine` — mine a block (JSON body: `{ "data": "your transaction" }`)
- `GET /search?q=<query>` — search blocks and transactions

## Tech Stack

- **Backend**: Go (standard library HTTP, no framework)
- **Frontend**: React, Vite
- **Hashing**: SHA-256 for block hashes and Merkle tree
