import express from 'express';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';
import prettier from 'prettier';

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
      console.log(`[SSR Server] Request: ${url}`);

      const appHtml = await render(url);
      console.log(`[SSR Server] Rendered HTML length: ${appHtml ? appHtml.length : 0}`);
      console.log(`[SSR Server] Rendered HTML preview (first 200 chars): ${appHtml ? appHtml.substring(0, 200) : 'NULL'}`);

      // Read index.html
      let template;
      if (isProduction) {
        const templatePath = path.resolve(__dirname, './dist/client/index.html');
        template = fs.readFileSync(templatePath, 'utf-8');
      } else {
        // Development: get HTML from Vite
        template = await vite.transformIndexHtml(url, fs.readFileSync(path.resolve(__dirname, './index.html'), 'utf-8'));
      }

      console.log(`[SSR Server] Template has root div: ${template.includes('<div id="root">')}`);
      console.log(`[SSR Server] Template root div empty: ${template.includes('<div id="root"></div>')}`);

      // Replace SSR placeholder with rendered content
      // Try multiple replacement strategies for compatibility
      let html = template;
      
      // Strategy 1: Replace placeholder comment
      if (html.includes('<!-- SSR_CONTENT -->')) {
        html = html.replace('<!-- SSR_CONTENT -->', appHtml || '');
        console.log('[SSR Server] Used placeholder replacement');
      } 
      // Strategy 2: Replace empty root div
      else if (html.includes('<div id="root"></div>')) {
        html = html.replace('<div id="root"></div>', `<div id="root">${appHtml || ''}</div>`);
        console.log('[SSR Server] Used empty div replacement');
      }
      // Strategy 3: Replace root div with any content (fallback)
      else {
        html = html.replace(/<div id="root">[\s\S]*?<\/div>/, `<div id="root">${appHtml || ''}</div>`);
        console.log('[SSR Server] Used regex replacement');
      }

      console.log(`[SSR Server] Final HTML has content in root: ${html.includes('<div id="root">') && !html.match(/<div id="root"><\/div>/)}`);
      
      // Format HTML for better readability (development only)
      if (!isProduction) {
        try {
          html = await prettier.format(html, {
            parser: 'html',
            printWidth: 120,
            tabWidth: 2,
            useTabs: false,
            htmlWhitespaceSensitivity: 'css',
            singleQuote: true,
            trailingComma: 'es5',
          });
          console.log('[SSR Server] HTML formatted with prettier');
        } catch (formatError) {
          console.warn('[SSR Server] HTML formatting failed, using unformatted HTML:', formatError.message);
        }
      }
      
      res.status(200).set({ 'Content-Type': 'text/html' }).end(html);
    } catch (e) {
      console.error('[SSR Server] Error:', e);
      console.error('[SSR Server] Error stack:', e.stack);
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
