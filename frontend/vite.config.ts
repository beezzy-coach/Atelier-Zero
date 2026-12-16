import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [
    sveltekit({
      // Application monopage : le fichier index.html sert toutes les routes.
      adapter: adapter({ fallback: 'index.html' }),
      paths: { base: (process.env.BASE_PATH ?? '').replace(/\/$/, '') as '' | `/${string}` }
    })
  ]
});
