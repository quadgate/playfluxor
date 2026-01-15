# Hiểu Rõ Cơ Chế Server-Side Rendering (SSR) với React và Vite

## Giới Thiệu

Server-Side Rendering (SSR) là kỹ thuật render React components trên server trước khi gửi HTML về client. Điều này giúp cải thiện SEO, performance và user experience. Bài viết này sẽ giải thích chi tiết cơ chế SSR trong một ứng dụng React được tích hợp với Go backend và WordPress.

### Lợi Ích của SSR

- **SEO (Search Engine Optimization)**: HTML có sẵn nội dung khi bot crawl, search engines có thể index ngay lập tức
- **Performance**: First Contentful Paint (FCP) nhanh hơn, user thấy nội dung ngay
- **Security**: Source code không bị expose trong production
- **User Experience**: Nội dung hiển thị ngay cả khi JavaScript chậm

## 1. Kiến Trúc Tổng Quan

Hệ thống SSR này sử dụng kiến trúc 3 tầng:

1. **Go Server (Port 8050)**: Backend API và reverse proxy
2. **Node.js SSR Server (Port 3001)**: Xử lý SSR rendering
3. **React Application**: Frontend với React Router

### Sơ Đồ 1: Kiến Trúc Tổng Quan

```mermaid
flowchart TB
    Browser[Browser Client] -->|HTTP Request| GoServer[Go Server :8050]
    GoServer -->|Proxy Request| SSRNode[Node.js SSR Server :3001]
    
    subgraph DevMode[Development Mode]
        SSRNode -->|Load via Vite| ViteDev[Vite Dev Server]
        ViteDev -->|Transform TSX| EntryServer[entry-server.tsx]
        EntryServer -->|renderToString| ReactSSR[React SSR]
        ReactSSR -->|HTML String| SSRNode
        ViteDev -->|Transform HTML| IndexHTML[index.html template]
    end
    
    subgraph ProdMode[Production Mode]
        SSRNode -->|Import| BuiltServer[dist/server/entry-server.js]
        BuiltServer -->|renderToString| ReactSSR2[React SSR]
        ReactSSR2 -->|HTML String| SSRNode
        SSRNode -->|Read| BuiltHTML[dist/client/index.html]
    end
    
    SSRNode -->|Merge HTML| FinalHTML[Final HTML Response]
    FinalHTML -->|Return| GoServer
    GoServer -->|Response| Browser
    Browser -->|Hydrate| ClientJS[Client JavaScript Bundle]
```

## 2. Request Flow Chi Tiết

### Sơ Đồ 2: Request Flow Sequence

```mermaid
sequenceDiagram
    participant Browser
    participant GoServer as Go Server :8050
    participant NodeSSR as Node.js SSR :3001
    participant EntryServer as entry-server.tsx/js
    participant ReactDOM as react-dom/server
    participant HTMLTemplate as index.html
    participant ClientJS as Client Bundle
    
    Browser->>GoServer: GET /posts
    GoServer->>NodeSSR: Proxy request to :3001
    NodeSSR->>EntryServer: import render()
    EntryServer->>EntryServer: Parse URL → location="/posts"
    EntryServer->>GoServer: Fetch data from /api/wordpress/posts
    GoServer-->>EntryServer: JSON data
    EntryServer->>ReactDOM: renderToString(<PostsPage />)
    ReactDOM-->>EntryServer: HTML string: "<div>Posts...</div>"
    EntryServer->>HTMLTemplate: Read template
    HTMLTemplate-->>EntryServer: Template with <script> tags
    EntryServer->>EntryServer: Inject HTML into <div id="root">
    EntryServer-->>NodeSSR: Complete HTML document
    NodeSSR-->>GoServer: HTML response
    GoServer-->>Browser: Final HTML
    Browser->>Browser: Parse HTML + Load CSS
    Browser->>ClientJS: Load JS bundle
    ClientJS->>Browser: React.hydrate() - Attach event listeners
```

## 3. Development Mode

Trong development mode, hệ thống sử dụng Vite dev server để transform code on-the-fly.

### Sơ Đồ 3: Development Mode Flow

```mermaid
flowchart LR
    Request[HTTP Request] --> GoProxy[Go Server Proxy]
    GoProxy --> NodeSSR[Node.js SSR Server]
    
    subgraph DevServer[Vite Dev Server]
        NodeSSR --> ViteMiddleware[Vite Middleware]
        ViteMiddleware --> TransformTSX[Transform TSX/TS]
        TransformTSX --> HMR[Hot Module Replacement]
        HMR --> SourceFiles[Serve Source Files]
    end
    
    NodeSSR --> LoadEntry[Load entry-server.tsx]
    LoadEntry --> ViteSSRLoad[vite.ssrLoadModule]
    ViteSSRLoad --> RenderReact[Render React]
    RenderReact --> HTMLString[HTML String]
    
    NodeSSR --> ReadTemplate[Read index.html]
    ReadTemplate --> ViteTransform[vite.transformIndexHtml]
    ViteTransform --> InjectHTML[Inject HTML into template]
    InjectHTML --> Response[HTML Response]
    
    SourceFiles -.->|HMR Updates| Browser[Browser]
```

### Đặc Điểm Development Mode

- **Vite Dev Server**: Transform TSX/TS files on-the-fly
- **Hot Module Replacement (HMR)**: Auto-reload khi code thay đổi
- **Source Files Exposed**: `.tsx`, `.ts`, `.css` files được serve trực tiếp
- **Slower Performance**: Transform code mỗi request

## 4. Production Mode

Khi build ra production, tất cả code được bundle và optimize.

### Sơ Đồ 4: Production Mode Flow

```mermaid
flowchart LR
    Request[HTTP Request] --> GoProxy[Go Server Proxy]
    GoProxy --> NodeSSR[Node.js SSR Server]
    
    subgraph StaticFiles[Static Files]
        NodeSSR --> ServeStatic[express.static dist/client]
        ServeStatic --> BundledJS[Bundled JS/CSS]
        ServeStatic --> HTMLTemplate[dist/client/index.html]
    end
    
    subgraph ServerBundle[Server Bundle]
        NodeSSR --> ImportServer[import dist/server/entry-server.js]
        ImportServer --> RenderFunction[render function]
        RenderFunction --> RenderReact[Render React]
        RenderReact --> HTMLString[HTML String]
    end
    
    HTMLString --> MergeHTML[Merge with template]
    HTMLTemplate --> MergeHTML
    MergeHTML --> Response[HTML Response]
    
    style BundledJS fill:#e1f5e1
    style HTMLTemplate fill:#e1f5e1
    style ImportServer fill:#e1f5e1
```

### Đặc Điểm Production Mode

- **Pre-built Bundles**: Code đã được bundle và minify
- **No Source Files**: Chỉ bundle được serve, source code ẩn
- **Fast Performance**: Không cần transform, chỉ import bundle
- **Optimized**: Code splitting, tree shaking, minification

## 5. Build Process

### Sơ Đồ 5: Build Process Flow

```mermaid
flowchart TB
    subgraph Input[Input Files]
        EntryServer[src/entry-server.tsx]
        EntryClient[src/entry-client.tsx]
        IndexHTML[index.html]
        Components[React Components]
        Styles[CSS Files]
    end
    
    subgraph BuildCommands[Build Commands]
        BuildClient["npm run build:client<br/>vite build --outDir dist/client"]
        BuildServer["npm run build:server<br/>vite build --ssr src/entry-server.tsx<br/>--outDir dist/server"]
    end
    
    subgraph Output[Output Structure]
        ClientDist[dist/client/]
        ClientDist --> ClientHTML[index.html]
        ClientDist --> ClientAssets[assets/]
        ClientAssets --> ClientJS[index-abc123.js<br/>minified, bundled]
        ClientAssets --> ClientCSS[index-def456.css<br/>minified, bundled]
        
        ServerDist[dist/server/]
        ServerDist --> ServerJS[entry-server.js<br/>bundled SSR function]
    end
    
    Input --> BuildCommands
    BuildCommands --> Output
    
    style ClientJS fill:#e1f5e1
    style ClientCSS fill:#e1f5e1
    style ServerJS fill:#e1f5e1
```

### Build Commands

```bash
# Build client bundle
npm run build:client
# → Tạo dist/client/ với:
#   - index.html (template)
#   - assets/index-abc123.js (bundled, minified)
#   - assets/index-def456.css (bundled, minified)

# Build server bundle
npm run build:server
# → Tạo dist/server/entry-server.js (bundled SSR render function)

# Build cả hai
npm run build
```

## 6. Hydration Process

Sau khi browser nhận HTML từ server, client-side code sẽ "hydrate" để attach event listeners.

### Sơ Đồ 6: Hydration Process

```mermaid
sequenceDiagram
    participant Server
    participant Browser
    participant HTMLDoc as HTML Document
    participant ClientJS as Client Bundle
    participant ReactDOM as react-dom/client
    
    Server->>Browser: HTML with SSR content
    Browser->>HTMLDoc: Parse HTML
    HTMLDoc->>HTMLDoc: Display content immediately
    Browser->>ClientJS: Load JS bundle
    ClientJS->>ClientJS: Check hasSSRContent
    alt Has SSR Content
        ClientJS->>ReactDOM: createRoot(root, { hydrate: true })
        ReactDOM->>HTMLDoc: Attach event listeners
        ReactDOM->>HTMLDoc: Match existing DOM
        ReactDOM->>HTMLDoc: Enable interactivity
    else No SSR Content
        ClientJS->>ReactDOM: createRoot(root)
        ReactDOM->>HTMLDoc: Render from scratch
    end
    ReactDOM-->>Browser: App is interactive
```

### Code: entry-client.tsx

```typescript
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
```

## 7. Code Examples

### 7.1 Entry Server (entry-server.tsx)

File này chứa function `render()` để render React components:

```typescript
import { renderToString } from 'react-dom/server';
import App from './App';
import PostsPage from './pages/PostsPage';

// Helper to fetch post data for SSR
async function fetchPostForSSR(postId: string): Promise<any> {
  const apiUrl = process.env.API_URL || 
    (process.env.NODE_ENV === 'production' ? '' : 'http://localhost:8050');
  
  const apiEndpoint = apiUrl 
    ? `${apiUrl}/api/wordpress/posts/${postId}`
    : `/api/wordpress/posts/${postId}`;
  
  const response = await fetch(apiEndpoint, {
    headers: { 'Accept': 'application/json' },
  });
  
  if (!response.ok) return null;
  return await response.json();
}

export async function render(url: string) {
  // 1. Parse URL → location
  let location = url.split('?')[0].split('#')[0];
  if (!location.startsWith('/')) {
    location = '/' + location;
  }
  
  // 2. Detect route and fetch data if needed
  const postDetailMatch = location.match(/^\/post\/(\d+)$/);
  if (postDetailMatch) {
    const postId = postDetailMatch[1];
    const postData = await fetchPostForSSR(postId);
  }
  
  // 3. Render React component với StaticRouter
  const { StaticRouter } = await import('react-router-dom');
  const html = renderToString(
    <StaticRouter location={location}>
      <PostsPage />
    </StaticRouter>
  );
  
  // 4. Return HTML string
  return html;
}
```

### 7.2 Server Handler (server.js)

File này xử lý request và merge HTML:

```javascript
import express from 'express';
import fs from 'fs';
import path from 'path';

const isProduction = process.env.NODE_ENV === 'production';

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
    });
    app.use(vite.middlewares);

    // Load entry-server through Vite
    const serverEntryPath = path.resolve(__dirname, './src/entry-server.tsx');
    const serverEntry = await vite.ssrLoadModule(serverEntryPath);
    render = serverEntry.render;
  }

  // SSR handler
  app.use('*', async (req, res) => {
    // 1. Render React → HTML string
    const appHtml = await render(req.originalUrl);
    
    // 2. Read HTML template
    let template = isProduction
      ? fs.readFileSync('./dist/client/index.html', 'utf-8')
      : await vite.transformIndexHtml(url, fs.readFileSync('./index.html', 'utf-8'));
    
    // 3. Inject HTML vào root div
    html = template.replace(
      '<div id="root"></div>',
      `<div id="root">${appHtml}</div>`
    );
    
    // 4. Return complete HTML
    res.status(200).set({ 'Content-Type': 'text/html' }).end(html);
  });

  return app;
}

createServer().then(app => {
  app.listen(3001, () => {
    console.log(`🚀 SSR Server running at http://localhost:3001`);
  });
});
```

### 7.3 Go SSR Handler (pkg/web/ssr_handler.go)

Go server proxy request đến Node.js SSR server:

```go
package web

type SSRHandler struct {
    ssrServerURL string
    httpClient   *http.Client
    timeout      time.Duration
}

func (h *SSRHandler) Handle(ctx *FastRequestContext) error {
    // Build the full URL for the SSR server
    url := h.ssrServerURL + string(ctx.RequestCtx.RequestURI())

    // Create HTTP request
    req, err := http.NewRequest(
        string(ctx.Method()),
        url,
        bytes.NewReader(ctx.RequestCtx.PostBody()),
    )
    if err != nil {
        return err
    }

    // Copy headers
    ctx.RequestCtx.Request.Header.VisitAll(func(key, value []byte) {
        req.Header.Set(string(key), string(value))
    })

    // Make request to SSR server
    resp, err := h.httpClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    // Copy response
    ctx.RequestCtx.SetStatusCode(resp.StatusCode)
    for key, values := range resp.Header {
        for _, value := range values {
            ctx.RequestCtx.Response.Header.Add(key, value)
        }
    }

    body, _ := io.ReadAll(resp.Body)
    ctx.RequestCtx.SetBody(body)
    return nil
}
```

### 7.4 Vite Configuration (vite.config.ts)

```typescript
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
    conditions: ['import', 'module', 'browser', 'default'],
  },
  ssr: {
    // Externalize React - use Node's native module resolution
    external: ['react', 'react-dom', 'react-router-dom'],
    resolve: {
      conditions: ['import', 'module'],
    },
  },
  optimizeDeps: {
    // Pre-bundle React for client
    include: ['react', 'react-dom'],
  },
  build: {
    rollupOptions: {
      input: {
        client: './index.html',           // Client entry
        server: './src/entry-server.tsx', // Server entry
      },
    },
  },
});
```

## 8. So Sánh Development vs Production

| Aspect | Development | Production |
|--------|------------|------------|
| **File Source** | `.tsx`, `.ts` files exposed | Chỉ bundle JS/CSS |
| **Vite Server** | Chạy với HMR | Không cần |
| **Entry Server** | Load qua `vite.ssrLoadModule()` | Import từ `dist/server/entry-server.js` |
| **HTML Template** | Transform qua Vite | Đọc trực tiếp từ `dist/client/index.html` |
| **Performance** | Chậm hơn (transform on-the-fly) | Nhanh hơn (pre-built) |
| **File Size** | Source files lớn | Bundle minified, nhỏ hơn |
| **Security** | Source code exposed | Source code ẩn |
| **Hot Reload** | Có (HMR) | Không |
| **Build Time** | Không cần build | Cần build trước |
| **Error Messages** | Chi tiết với source maps | Minified, khó debug |
| **Bundle Optimization** | Không | Có (code splitting, tree shaking) |

## 9. Kết Quả HTML Sau Khi Build

Sau khi build và render, HTML được tạo ra sẽ như sau:

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <title>Fluxor SSR - Posts</title>
    <link rel="stylesheet" href="/assets/index-def456.css">
  </head>
  <body>
    <div id="root">
      <!-- HTML được render từ React SSR -->
      <div class="app">
        <header>...</header>
        <div class="container">
          <h1>Posts</h1>
          <div class="post-list">
            <article>Post 1</article>
            <article>Post 2</article>
          </div>
        </div>
      </div>
    </div>
    <!-- Client bundle để hydrate -->
    <script type="module" src="/assets/index-abc123.js"></script>
  </body>
</html>
```

## 10. Cách Build và Chạy Production

### Build Commands

```bash
cd examples/ssr-app

# Build cả client và server
npm run build

# Hoặc build riêng
npm run build:client  # → dist/client/
npm run build:server  # → dist/server/
```

### Chạy Production Server

```bash
# Set environment variable
export NODE_ENV=production

# Start server
npm start
# hoặc
node server.js
```

### Cấu Trúc Sau Khi Build

```
dist/
├── client/                    # Client-side bundle
│   ├── index.html            # Template với <script> tags
│   ├── assets/
│   │   ├── index-abc123.js   # Bundled React app (minified)
│   │   ├── index-def456.css  # Bundled CSS (minified)
│   │   └── ...
│   └── vite.svg              # Static assets
│
└── server/                    # Server-side bundle
    └── entry-server.js       # Bundled SSR render function
```

## 11. Best Practices

1. **Data Fetching**: Fetch data trong `render()` function trước khi render
2. **Error Handling**: Luôn có fallback HTML khi render fail
3. **Performance**: Cache rendered HTML cho static pages
4. **Security**: Không expose sensitive data trong SSR HTML
5. **SEO**: Đảm bảo meta tags được set đúng trong SSR
6. **Hydration**: Đảm bảo SSR HTML match với client render để tránh hydration mismatch

## 12. Kết Luận

Server-Side Rendering với React và Vite cung cấp:

- ✅ **SEO-friendly**: HTML có sẵn nội dung
- ✅ **Performance**: Fast First Contentful Paint
- ✅ **Security**: Source code không expose trong production
- ✅ **Developer Experience**: HMR trong development, optimized build trong production

Kiến trúc này phù hợp cho các ứng dụng cần SEO tốt và performance cao, đặc biệt khi tích hợp với backend Go và WordPress API.

---

**Tags:** React, SSR, Server-Side Rendering, Vite, TypeScript, Go, WordPress, Web Development

**Categories:** Web Development, React, Server-Side Rendering
