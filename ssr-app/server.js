import express from 'express';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const isProduction = process.env.NODE_ENV === 'production';
const port = process.env.PORT || 3001;

async function createServer() {
  const app = express();

  // Serve static files
  const distPath = isProduction
    ? path.resolve(__dirname, './dist/client')
    : path.resolve(__dirname, './dist/client');

  app.use(express.static(distPath, { index: false }));

  // WordPress API endpoints are handled by Go backend
  // This server only handles SSR rendering

  // SSR handler
  app.use('*', async (req, res) => {
    try {
      const url = req.originalUrl;

      // In production, use built server bundle
      // In development, we'll need to handle this differently
      let render;
      if (isProduction) {
        const serverEntryPath = path.resolve(__dirname, './dist/server/entry-server.js');
        const { render: serverRender } = await import(serverEntryPath);
        render = serverRender;
      } else {
        // Development: use Vite's SSR
        const { createServer: createViteServer } = await import('vite');
        const vite = await createViteServer({
          server: { middlewareMode: true },
          appType: 'custom',
        });
        app.use(vite.ssrLoadModule);

        // For dev, we'll do a simpler approach
        const { renderToString } = await import('react-dom/server');
        const { default: App } = await import('./src/App.tsx');
        const React = await import('react');
        render = () => renderToString(React.createElement(App));
      }

      const appHtml = render(url);

      // Read index.html
      const templatePath = path.resolve(distPath, './index.html');
      let template = fs.readFileSync(templatePath, 'utf-8');

      // Replace SSR placeholder with rendered content
      const html = template.replace('<!-- SSR_CONTENT -->', appHtml);

      res.status(200).set({ 'Content-Type': 'text/html' }).end(html);
    } catch (e) {
      console.error(e);
      res.status(500).end(e.message);
    }
  });

  return app;
}

createServer().then(app => {
  app.listen(port, () => {
    console.log(`🚀 SSR Server running at http://localhost:${port}`);
    console.log(`📦 Mode: ${isProduction ? 'production' : 'development'}`);
  });
});
