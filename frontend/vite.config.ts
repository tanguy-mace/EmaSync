import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
  plugins: [svelte()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8420',
        changeOrigin: true,
      }
    }
  },
  build: {
    outDir: '../internal/server/webdist',
    emptyOutDir: true,
    target: 'es2020'
  }
});
