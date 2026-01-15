import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
    // Ensure proper module resolution for SSR
    conditions: ['import', 'module', 'browser', 'default'],
  },
  ssr: {
    // Externalize React and react-router-dom - use Node's native module resolution
    // This avoids the CommonJS 'module' issue in ESM context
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
        client: './index.html',
        server: './src/entry-server.tsx',
      },
    },
  },
});
