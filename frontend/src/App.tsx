import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter, Routes, Route, Link } from 'react-router-dom';
import './App.css';
import SchemaList from './components/schemas/SchemaList';
import ObjectList from './components/objects/ObjectList';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <div className="app">
          <nav className="nav">
            <h1>Data Entry App</h1>
            <div className="nav-links">
              <Link to="/">Schemas</Link>
              <Link to="/objects">Objects</Link>
            </div>
          </nav>
          <main className="main">
            <Routes>
              <Route path="/" element={<SchemaList />} />
              <Route path="/objects" element={<ObjectList />} />
              <Route path="/objects/:schemaId" element={<ObjectList />} />
            </Routes>
          </main>
        </div>
      </BrowserRouter>
    </QueryClientProvider>
  );
}

export default App;
