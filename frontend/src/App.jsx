import { useState } from 'react';
import MineForm from './components/MineForm';
import BlockChainView from './components/BlockChainView';
import Search from './components/Search';
import './App.css';

function App() {
  const [refreshTrigger, setRefreshTrigger] = useState(0);

  function handleMined() {
    setRefreshTrigger((t) => t + 1);
  }

  return (
    <div className="app">
      <header className="header">
        <h1>Taha Umar Blockchain</h1>
      </header>

      <main>
        <MineForm onMined={handleMined} />
        <BlockChainView refreshTrigger={refreshTrigger} />
        <Search />
      </main>
    </div>
  );
}

export default App;
