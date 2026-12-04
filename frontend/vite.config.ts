import {defineConfig} from 'vite'
import {svelte} from '@sveltejs/vite-plugin-svelte'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [svelte()],
  // The highlighter worker loads grammars on demand, which needs ES modules.
  worker: {format: 'es'},
})
