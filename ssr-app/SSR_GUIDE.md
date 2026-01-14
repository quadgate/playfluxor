# Server-Side Rendering (SSR) Guide

## How SSR Works in This Application

### Architecture

```
Client Request (http://localhost:8080/about)
    ↓
Go Backend (FastHTTP Server :8080)
    ↓
SSR Handler (proxies to Node.js SSR server)
    ↓
Node.js SSR Server (:3001)
    ↓
Vite SSR Module Loader
    ↓
entry-server.tsx (render function)
    ↓
React renderToString()
    ↓
HTML with pre-rendered content
    ↓
Return to client
```

### Current Setup

1. **Go Backend** (`cmd/ssr-example/main.go`)
   - FastHTTP server on port 8080
   - Routes `/api/*` to Go handlers
   - All other routes (`/*`) go to SSR handler
   - SSR handler proxies to Node.js server on port 3001

2. **Node.js SSR Server** (`ssr-app/server.js`)
   - Express server on port 3001
   - Uses Vite for development (HMR, TSX support)
   - Loads `entry-server.tsx` via Vite SSR
   - Renders React app to HTML string
   - Injects HTML into `index.html` template

3. **React App** (`ssr-app/src/`)
   - Uses React Router v7 with `Routes` and `Route`
   - `StaticRouter` wraps app for SSR
   - Components must be SSR-compatible (no `window`, `document` in render)

### SSR Flow

1. **Request arrives** at Go backend (`:8080`)
2. **SSR Handler** creates HTTP request to Node.js server (`:3001`)
3. **Node.js server** calls `render(url)` from `entry-server.tsx`
4. **React Router** matches route using `StaticRouter`
5. **Component renders** to HTML string via `renderToString`
6. **HTML injected** into template and returned
7. **Client hydrates** the pre-rendered HTML

### Current Issue

Some routes (`/about`, `/posts`) are not rendering SSR content. Possible causes:

1. **Route matching issue** - StaticRouter not matching routes correctly
2. **Component errors** - Components using client-only APIs in render
3. **Vite SSR issue** - Module loading problems

### Debugging SSR

#### Check if SSR is working:
```bash
# Should return HTML with content in <div id="root">
curl http://localhost:3001/about | grep -A 5 '<div id="root">'
```

#### Check SSR server logs:
```bash
# Look for [SSR] log messages in Node.js server console
# Should see: "Starting render", "Render complete", etc.
```

#### Test render function directly:
```javascript
// In Node.js console or test script
const { render } = await import('./src/entry-server.tsx');
const html = await render('/about');
console.log('HTML length:', html.length);
console.log('First 500 chars:', html.substring(0, 500));
```

### Fixing SSR Issues

#### 1. Ensure components are SSR-compatible

**❌ Bad (client-only code in render):**
```tsx
function Component() {
  const [data, setData] = useState(window.location.href); // ERROR: window not available on server
  return <div>{data}</div>;
}
```

**✅ Good (client-only code in useEffect):**
```tsx
function Component() {
  const [data, setData] = useState('');
  
  useEffect(() => {
    // This only runs on client
    if (typeof window !== 'undefined') {
      setData(window.location.href);
    }
  }, []);
  
  return <div>{data}</div>;
}
```

#### 2. Check route matching

Ensure routes are defined correctly:
```tsx
<Routes>
  <Route path="/about" element={<AboutPage />} />
  <Route path="/posts" element={<PostsPage />} />
  <Route path="/" element={<HomePage />} />
</Routes>
```

#### 3. Verify StaticRouter location

The `location` prop should be the URL path (without query string):
```tsx
<StaticRouter location="/about">  // ✅ Correct
<StaticRouter location="/about?foo=bar">  // ⚠️ May cause issues
```

#### 4. Check for errors in components

Look for:
- `window`, `document`, `localStorage` in render
- `useEffect` with dependencies that cause infinite loops
- Async operations in render
- Import errors

### Production Build

For production, build both client and server:

```bash
cd ssr-app
npm run build
```

This creates:
- `dist/client/` - Static assets for client
- `dist/server/` - Server bundle for SSR

Then run with `NODE_ENV=production`:
```bash
NODE_ENV=production node server.js
```

### Performance

SSR adds latency but improves:
- **SEO** - Search engines see full content
- **Initial load** - Users see content immediately
- **Social sharing** - Open Graph tags work correctly

Expected SSR response time: **10-50ms** (depending on route complexity)

### Troubleshooting

#### Empty render
- Check component for client-only code
- Verify route is defined
- Check console for errors

#### Route not matching
- Ensure route path matches exactly
- Check StaticRouter location prop
- Verify Routes component structure

#### Build errors
- Clear `node_modules` and reinstall
- Check TypeScript errors
- Verify all imports are correct
