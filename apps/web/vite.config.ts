import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { TanStackRouterVite } from '@tanstack/router-plugin/vite'
import { visualizer } from 'rollup-plugin-visualizer'
import path from 'path'
import { SCENE_OPTIMIZE_DEPS, scene3dTranscoder, sceneBundled } from './vite.scene3d.ts'

const apiProxyTarget = process.env.VITE_API_PROXY_TARGET ?? 'http://127.0.0.1:8000'

// https://vite.dev/config/
export default defineConfig(({ command, mode }) => {
  const bundled = sceneBundled(command, process.env.LEVELUP_WEB_TARGET)
  return {
    define: { __SCENE3D_BUNDLED__: JSON.stringify(bundled) },
    // Scène 3D servie depuis son paquet en développement, à côté de son transcodeur (voir vite.scene3d.ts)
    optimizeDeps: SCENE_OPTIMIZE_DEPS,
    plugins: [
      // Plugin TanStack Router — génère les types de routes depuis src/routes/
      // routeFileIgnorePattern : exclut les tests colocalisés (ex. __root.test.tsx)
      // du scan de routes — sinon le codegen avertit « does not export a Route ».
      TanStackRouterVite({
        target: 'react',
        autoCodeSplitting: true,
        routeFileIgnorePattern: '\\.test\\.tsx?$',
      }),
      react(),
      tailwindcss(),
      // Scène 3D et son transcodeur : bureau seulement (LEVELUP_WEB_TARGET=desktop, voir vite.scene3d.ts)
      scene3dTranscoder({ bundled }),
      // Analyse du bundle : ANALYZE=true vite build → ouvre dist/stats.html
      ...(mode === 'analyze' ? [visualizer({ open: true, filename: 'dist/stats.html', gzipSize: true, brotliSize: true })] : []),
    ],
    resolve: {
      alias: {
        '@': path.resolve(import.meta.dirname, './src'),
      },
    },
    server: {
      port: 5173,
      // Proxy dev : redirige /api/** vers l'API Go configurée
      proxy: {
        '/api': {
          target: apiProxyTarget,
          changeOrigin: true,
        },
        '/static': {
          target: apiProxyTarget,
          changeOrigin: true,
        },
      },
    },
    test: {
      environment: 'jsdom',
      globals: true,
      setupFiles: ['./src/test/setup.ts'],
      // Un seul balayage de src/ pour tous les garde-rails d'une exécution (src/test/srcSnapshot.ts).
      globalSetup: ['./src/test/srcSnapshotRun.globalSetup.ts'],
      // Exclure les tests Playwright (e2e/) qui sont exécutés par leur propre runner
      exclude: ['**/node_modules/**', '**/e2e/**'],
      coverage: {
        provider: 'v8',
        reporter: ['text', 'lcov', 'html'],
        reportsDirectory: './coverage',
        include: ['src/**/*.{ts,tsx}'],
        exclude: [
          'src/test/**',
          'src/**/*.d.ts',
          'src/routes/**/*.lazy.tsx',
          'src/main.tsx',
        ],
      },
    },
  }
})
