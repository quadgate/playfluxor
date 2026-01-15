# SSR Troubleshooting Guide

## Current Status

✅ **Working:** Home page (`/`) - SSR renders correctly
❌ **Not Working:** `/about`, `/posts` - Empty render

## How to Verify SSR is Working

### 1. Check SSR Server Directly

```bash
# Should return HTML with content
curl http://localhost:3001/about | grep -A 10 '<div id="root">'
```

### 2. Check Through Go Backend

```bash
# Should return HTML with content
curl http://localhost:8080/about | grep -A 10 '<div id="root">'
```

### 3. Check Browser

1. Open browser DevTools
2. Disable JavaScript
3. Visit `http://localhost:8080/about`
4. Should see full page content (not just empty div)

## Common Issues

### Issue 1: Empty Render

**Symptoms:** `<div id="root"></div>` is empty

**Causes:**
- Component uses `window` or `document` in render
- Route not matching in StaticRouter
- Component throws error during render
- useEffect with dependencies causing issues

**Solution:**
- Move client-only code to `useEffect`
- Check component for SSR compatibility
- Verify route paths match exactly

### Issue 2: Route Not Matching

**Symptoms:** Default route renders instead of specific route

**Causes:**
- Route path doesn't match URL
- StaticRouter location prop incorrect
- Routes component structure issue

**Solution:**
- Ensure route paths are exact: `/about` not `/about/`
- Check StaticRouter location prop
- Verify Routes component structure

### Issue 3: Component Errors

**Symptoms:** Error fallback renders or empty page

**Causes:**
- Import errors
- Type errors
- Runtime errors in component

**Solution:**
- Check console for errors
- Verify all imports are correct
- Test component in isolation

## Debugging Steps

### Step 1: Check SSR Server Logs

Look for `[SSR]` log messages:
```
[SSR] Starting render for URL: /about
[SSR] StaticRouter imported, rendering...
[SSR] Render complete, HTML length: 1234
```

### Step 2: Test Render Function

Create a test script to render directly:
```javascript
// test-render.js
import { render } from './src/entry-server.tsx';

const html = await render('/about');
console.log('HTML length:', html.length);
console.log('Content:', html.substring(0, 500));
```

### Step 3: Check Component Render

Temporarily simplify component to test:
```tsx
export default function AboutPage() {
  return <div>Test About Page</div>;
}
```

If this works, gradually add back features.

### Step 4: Verify Route Matching

Add logging to see which route matches:
```tsx
function App() {
  const location = useLocation();
  console.log('Current location:', location.pathname);
  // ...
}
```

## Quick Fixes

### Fix 1: Ensure SSR-Compatible Components

All components must:
- ✅ Not use `window`, `document`, `localStorage` in render
- ✅ Use `useEffect` for client-only code
- ✅ Handle undefined values gracefully
- ✅ Not throw errors during render

### Fix 2: Check Route Order

Routes are matched in order. More specific routes should come first:
```tsx
<Routes>
  <Route path="/post/:id" element={<PostDetail />} />  // Specific first
  <Route path="/posts" element={<PostsPage />} />
  <Route path="/about" element={<AboutPage />} />
  <Route path="/" element={<HomePage />} />  // Catch-all last
</Routes>
```

### Fix 3: Verify StaticRouter Location

The location should be the pathname only:
```tsx
// ✅ Correct
<StaticRouter location="/about">

// ❌ Wrong
<StaticRouter location="/about?foo=bar">
<StaticRouter location="http://localhost:8080/about">
```

## Testing SSR

### Manual Test

1. **Disable JavaScript in browser**
2. Visit `http://localhost:8080/about`
3. Should see full page content
4. If empty, SSR is not working

### Automated Test

```bash
# Check if SSR content exists
curl -s http://localhost:8080/about | grep -q "About Fluxor SSR" && echo "SSR OK" || echo "SSR FAILED"
```

## Next Steps

If SSR still doesn't work:

1. **Check SSR server console** for errors
2. **Test render function directly** with test script
3. **Simplify component** to isolate issue
4. **Check React Router version** compatibility
5. **Verify Vite SSR configuration**

## Current Configuration

- **React Router:** v7.12.0
- **React:** v19.2.3
- **Vite:** v6.4.1
- **SSR Server:** Express on port 3001
- **Go Backend:** FastHTTP on port 8080
