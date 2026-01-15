# Fluxor SSR App

Server-Side Rendered React application integrated with Fluxor Go backend.

## Features

- ✅ Server-Side Rendering (SSR) with React
- ✅ Client-side hydration
- ✅ Fast initial page load
- ✅ SEO-friendly
- ✅ TypeScript support
- ✅ Vite for fast builds

## Development

### Install Dependencies

```bash
npm install
```

### Run Development Server

```bash
npm run dev
```

The SSR server will start on `http://localhost:3001`

### Build for Production

```bash
npm run build
```

This will build both client and server bundles.

### Start Production Server

```bash
npm start
```

## Integration with Go Backend

The SSR server runs on port 3001 and can be integrated with the Go backend in two ways:

1. **Proxy Mode**: Go backend proxies requests to SSR server
2. **Direct Mode**: Go backend calls SSR server via HTTP

See `pkg/web/ssr_handler.go` for Go integration example.

## Project Structure

```
ssr-app/
├── src/
│   ├── App.tsx           # Main React component
│   ├── App.css           # Styles
│   ├── entry-client.tsx  # Client-side entry point
│   └── entry-server.tsx  # Server-side entry point
├── server.js             # Express SSR server
├── index.html            # HTML template
├── vite.config.ts        # Vite configuration
└── package.json          # Dependencies
```

## API Endpoints

- `GET /api/posts` - Returns mock posts data

## Notes

- The SSR server renders React components on the server
- Client-side JavaScript hydrates the server-rendered HTML
- Static assets are served from the `dist/client` directory
- In production, both client and server bundles are built separately
