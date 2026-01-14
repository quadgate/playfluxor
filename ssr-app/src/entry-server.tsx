import { renderToString } from 'react-dom/server';
import App from './App';

export async function render(url: string) {
  // Dynamic import to ensure we get the ESM version
  const { StaticRouter } = await import('react-router-dom');
  const html = renderToString(
    <StaticRouter location={url}>
      <App />
    </StaticRouter>
  );
  return html;
}
