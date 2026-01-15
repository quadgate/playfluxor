---
name: SSR Documentation with Diagrams
overview: Tạo document chi tiết về cơ chế SSR với các sơ đồ mermaid minh họa kiến trúc, flow request, build process, và so sánh development vs production
todos:
  - id: create-ssr-doc
    content: Tạo SSR_DOCUMENTATION.md với các sơ đồ mermaid (kiến trúc, flow, build, hydration)
    status: completed
  - id: create-html-version
    content: Tạo SSR_DOCUMENTATION.html với embedded mermaid.js cho WordPress
    status: completed
  - id: add-code-examples
    content: Thêm code examples từ entry-server.tsx, server.js, entry-client.tsx
    status: completed
  - id: add-comparison-table
    content: Thêm bảng so sánh Development vs Production chi tiết
    status: completed
---

# Plan: Document SSR Mechanism với Sơ Đồ

## Mục tiêu

Tạo document WordPress-ready về cơ chế SSR với các sơ đồ mermaid minh họa:

- Kiến trúc tổng quan
- Flow request (sequence diagram)
- Development vs Production comparison
- Build process
- Hydration process

## Files sẽ tạo

### 1. `examples/ssr-app/SSR_DOCUMENTATION.md`

Document chính với:

- **Sơ đồ 1: Kiến trúc tổng quan** - 3 tầng (Go Server, Node.js SSR, React App)
- **Sơ đồ 2: Request Flow Sequence** - Chi tiết từ browser → Go → Node → HTML
- **Sơ đồ 3: Development Mode Flow** - Vite dev server, HMR, source files
- **Sơ đồ 4: Production Mode Flow** - Built bundles, static files
- **Sơ đồ 5: Build Process** - Input → Build → Output structure
- **Sơ đồ 6: Hydration Process** - HTML → Client JS → React hydrate

### 2. `examples/ssr-app/SSR_DOCUMENTATION.html`

HTML version cho WordPress với:

- Embedded mermaid diagrams (sử dụng mermaid.js CDN)
- Formatting phù hợp WordPress editor
- Code blocks với syntax highlighting
- Tables so sánh

## Nội dung chi tiết

### Phần 1: Giới thiệu

- SSR là gì
- Lợi ích (SEO, Performance, Security)
- Kiến trúc 3 tầng

### Phần 2: Kiến trúc tổng quan (Sơ đồ 1)

```mermaid
flowchart TB
    Browser --> GoServer[Go Server :8050]
    GoServer --> SSRNode[Node.js SSR :3001]
    SSRNode --> ReactApp[React Application]
    ReactApp --> HTML[HTML Response]
```

### Phần 3: Request Flow (Sơ đồ 2)

Sequence diagram chi tiết:

- Browser request
- Go server proxy
- Node.js SSR render
- React renderToString
- HTML merge
- Response

### Phần 4: Development Mode (Sơ đồ 3)

- Vite dev server
- Source file serving
- HMR mechanism
- Transform on-the-fly

### Phần 5: Production Mode (Sơ đồ 4)

- Built bundles
- Static file serving
- Optimized rendering

### Phần 6: Build Process (Sơ đồ 5)

- Input files (entry-server.tsx, index.html)
- Vite build commands
- Output structure (dist/client, dist/server)

### Phần 7: Hydration (Sơ đồ 6)

- Server-rendered HTML
- Client bundle load
- React hydration
- Event listeners attach

### Phần 8: Code Examples

- entry-server.tsx render function
- server.js SSR handler
- entry-client.tsx hydration
- vite.config.ts configuration
- Go SSRHandler implementation

### Phần 9: So sánh Development vs Production

Bảng so sánh chi tiết

### Phần 10: Best Practices & Kết luận

## Technical Details

### Mermaid Diagrams sẽ tạo:

1. **Architecture Diagram** - Flowchart kiến trúc
2. **Sequence Diagram** - Request flow chi tiết
3. **State Diagram** - Development vs Production states
4. **Build Flow** - Build process visualization
5. **Hydration Flow** - Client-side hydration

### Format cho WordPress:

- HTML với `<div class="mermaid">` cho diagrams
- Include mermaid.js CDN script
- Code blocks với `<pre><code>`
- Tables với proper HTML structure
- Headings hierarchy (h1-h4)

## Implementation Notes

- Sử dụng mermaid syntax đúng chuẩn (no spaces in node IDs, proper quoting)
- Diagrams sẽ render trong WordPress nếu có mermaid.js plugin
- Fallback: Export diagrams as images nếu cần
- Document sẽ có cả markdown và HTML version