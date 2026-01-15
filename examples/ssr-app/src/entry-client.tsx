import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import { ErrorBoundary } from './components/ErrorBoundary';
import App from './App';

// Hydrate the server-rendered HTML
const rootElement = document.getElementById('root');

if (!rootElement) {
  throw new Error('Root element not found');
}

// Check if we have server-rendered content
const hasSSRContent = rootElement.innerHTML.trim() !== '' && 
  !rootElement.innerHTML.includes('<!-- SSR_CONTENT -->');

if (hasSSRContent) {
  // Hydrate existing server-rendered content
  createRoot(rootElement, { hydrate: true }).render(
    <StrictMode>
      <ErrorBoundary>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </ErrorBoundary>
    </StrictMode>
  );
} else {
  // Client-side only rendering (fallback)
  createRoot(rootElement).render(
    <StrictMode>
      <ErrorBoundary>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </ErrorBoundary>
    </StrictMode>
  );
}
