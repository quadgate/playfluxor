# SSR Fix Guide - Routes Not Rendering

## Current Status

✅ **Working:** Home page (`/`) - SSR renders correctly  
❌ **Not Working:** `/about`, `/posts`, `/test` - Empty render

## Problem Analysis

The issue appears to be that React Router v7's `Routes` component is not matching routes correctly when used with `StaticRouter` in SSR context.

### Observations

1. Home page (`/`) renders correctly - this is the default/catch-all route
2. Other routes (`/about`, `/posts`, `/test`) return empty `<div id="root"></div>`
3. Even a simple test component doesn't render
4. This suggests a routing issue, not a component issue

## Possible Causes

### 1. React Router v7 API Changes

React Router v7 may require different SSR setup:
- May need `createStaticHandler` + `StaticRouterProvider` instead of `StaticRouter`
- Routes configuration might need to be different
- Location prop format might be incorrect

### 2. Route Matching Issue

- StaticRouter might not be matching routes correctly
- Route paths might need exact matching
- Order of routes might matter

### 3. Component Rendering Issue

- Components might be throwing errors during SSR
- ErrorBoundary might be catching and hiding errors
- useEffect hooks might be causing issues

## Debugging Steps

### Step 1: Check SSR Server Logs

Look for `[SSR]` log messages in Node.js server console:
```
[SSR] Starting render for URL: /about
[SSR] React Router imported, available exports: [...]
[SSR] StaticRouter found, rendering...
[SSR] Rendering with location: "/about" (from URL: "/about")
[SSR] Render complete, HTML length: 0, location: /about
```

If HTML length is 0, the render is empty.

### Step 2: Test Direct Component Render

Try rendering a component directly without routing:

```tsx
// In entry-server.tsx, temporarily:
const html = renderToString(<AboutPage />);
```

If this works, the issue is with routing, not the component.

### Step 3: Check Route Configuration

Verify routes are defined correctly:
```tsx
<Routes>
  <Route path="/about" element={<AboutPage />} />
  <Route path="/" element={<HomePage />} />
</Routes>
```

### Step 4: Test with React Router v6 API

React Router v7 might have breaking changes. Consider:
1. Downgrading to v6 (if compatible)
2. Using v7's new SSR API (`createStaticHandler`)
3. Checking v7 migration guide

## Recommended Solutions

### Solution 1: Use React Router v7 SSR API

React Router v7 recommends using `createStaticHandler`:

```tsx
import { createStaticHandler, createStaticRouter, StaticRouterProvider } from 'react-router-dom/server';

const routes = [
  { path: '/', element: <HomePage /> },
  { path: '/about', element: <AboutPage /> },
  { path: '/posts', element: <PostsPage /> },
];

const handler = createStaticHandler(routes);

export async function render(url: string) {
  const request = new Request(`http://localhost${url}`);
  const context = await handler.query(request);
  
  const router = createStaticRouter(handler.dataRoutes, context);
  
  return renderToString(
    <StaticRouterProvider router={router} context={context} />
  );
}
```

### Solution 2: Simplify Route Structure

Try using a single route with conditional rendering:

```tsx
function App() {
  const location = useLocation();
  
  if (location.pathname === '/about') {
    return <AboutPage />;
  }
  if (location.pathname === '/posts') {
    return <PostsPage />;
  }
  return <HomePage />;
}
```

### Solution 3: Check for Client-Only Code

Ensure no components use client-only APIs in render:
- ❌ `window`, `document`, `localStorage` in render
- ✅ Use `useEffect` for client-only code
- ✅ Check all imports for client-only dependencies

## Current Implementation

### entry-server.tsx
- Uses `StaticRouter` from `react-router-dom`
- Passes `location` prop (pathname only)
- Wraps `App` component

### App.tsx
- Uses `Routes` and `Route` components
- Routes defined: `/`, `/about`, `/posts`, `/post/:id`, `/test`
- No ErrorBoundary in SSR (moved to client)

### Components
- All components check `typeof window !== 'undefined'` before using client APIs
- useEffect hooks only run on client
- No client-only code in render functions

## Next Steps

1. **Check React Router v7 documentation** for SSR setup
2. **Test with createStaticHandler** API (v7 recommended)
3. **Add more detailed logging** to see what's happening
4. **Test component rendering** without routing
5. **Consider downgrading** to React Router v6 if v7 has issues

## Quick Test

To verify if routing is the issue:

```tsx
// Temporarily in entry-server.tsx
const html = renderToString(
  <div>
    <h1>Direct Render Test</h1>
    <AboutPage />
  </div>
);
```

If this renders, the issue is definitely with routing.
