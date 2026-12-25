import { defineConfig } from 'astro/config';
import node from '@astrojs/node';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: process.env.PUBLIC_SITE_URL || 'https://rentalmobilvipjogja.com',
  output: 'server',
  adapter: node({
    mode: 'standalone',
  }),
  security: {
    checkOrigin: false,
  },
  vite: {
    plugins: [tailwindcss()],
    server: {
      proxy: {
        '/api': process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080',
        '/uploads': process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080',
        '/admin': process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080',
      },
    },
  },
});
