import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  ssr: {
    noExternal: ['react', 'react-dom'],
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
