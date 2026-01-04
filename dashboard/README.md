# Fluxor Dashboard

React-based dashboard for monitoring Fluxor system metrics.

## Development

The dashboard is a React app built with Vite. To develop:

1. Install dependencies:
   ```bash
   npm install
   ```

2. Start the development server:
   ```bash
   npm run dev
   ```

3. Configure Vite to proxy API calls to the Fluxor backend:
   
   The dashboard will fetch metrics from `/api/dashboard/metrics`. 
   Configure Vite proxy in `vite.config.ts` to forward API requests to your Fluxor server.

   Example `vite.config.ts`:
   ```typescript
   export default defineConfig({
     server: {
       proxy: {
         '/api': {
           target: 'http://localhost:8080',
           changeOrigin: true,
         },
       },
     },
   });
   ```

4. Access the dashboard at `http://localhost:5173` (or the port Vite assigns)

## Building for Production

1. Build the dashboard:
   ```bash
   npm run build
   ```

2. The build output will be in the `dist/` directory

3. Serve the built files:
   - Option 1: Use a reverse proxy (nginx, Caddy, etc.) to serve `dist/` and proxy `/api/*` to Fluxor backend
   - Option 2: Use a reverse proxy (nginx, Caddy, etc.) to serve `dist/` and proxy `/api/*` to Fluxor backend

## API Integration

The dashboard fetches metrics from the following endpoints:

- `GET /api/dashboard/metrics` - Returns dashboard metrics (executors, worker pools, etc.)
- `GET /api/dashboard/health` - Returns health status

Register these endpoints in your Fluxor application:

```go
import (
    "github.com/fluxorio/fluxor/pkg/web"
    "github.com/fluxorio/fluxor/pkg/web/dashboard"
)

router := server.FastRouter()
dashboard.Register(router, "")
```

## Features

- Real-time metrics display
- Throughput charts
- Latency monitoring
- Worker utilization
- Active executors/pools count
