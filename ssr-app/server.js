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

  let vite;
  let render;

  if (isProduction) {
    // Production: serve static files and use built server bundle
    const distPath = path.resolve(__dirname, './dist/client');
    app.use(express.static(distPath, { index: false }));

    const serverEntryPath = path.resolve(__dirname, './dist/server/entry-server.js');
    const { render: serverRender } = await import(serverEntryPath);
    render = serverRender;
  } else {
    // Development: create Vite server
    const { createServer: createViteServer } = await import('vite');
    vite = await createViteServer({
      server: { middlewareMode: true },
      appType: 'custom',
      ssr: {
        // Prefer ESM version for better compatibility
        resolve: {
          externalConditions: ['import', 'module', 'default'],
        },
      },
    });

    // Use Vite's connect instance as middleware
    app.use(vite.middlewares);

    // Load entry-server through Vite (handles TSX/TS files)
    // Use absolute path for better resolution
    const serverEntryPath = path.resolve(__dirname, './src/entry-server.tsx');
    const serverEntry = await vite.ssrLoadModule(serverEntryPath);
    render = serverEntry.render;
  }

  // WordPress API endpoints are handled by Go backend
  // This server only handles SSR rendering

  // SSR handler
  app.use('*', async (req, res) => {
    try {
      const url = req.originalUrl;

      const appHtml = await render(url);

      // Read index.html
      let template;
      if (isProduction) {
        const templatePath = path.resolve(__dirname, './dist/client/index.html');
        template = fs.readFileSync(templatePath, 'utf-8');
      } else {
        // Development: get HTML from Vite
        template = await vite.transformIndexHtml(url, fs.readFileSync(path.resolve(__dirname, './index.html'), 'utf-8'));
      }

      // Replace SSR placeholder with rendered content
      const html = template.replace('<!-- SSR_CONTENT -->', appHtml);

      res.status(200).set({ 'Content-Type': 'text/html' }).end(html);
    } catch (e) {
      console.error('SSR Error:', e);
      if (vite) {
        vite.ssrFixStacktrace(e);
      }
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
