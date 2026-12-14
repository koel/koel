/// <reference types="vite-plus/test" />
import { defineConfig } from 'vite-plus'
import type { Plugin } from 'vite-plus'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import laravel from 'laravel-vite-plugin'
import { resolve } from 'path'
import { createHash } from 'crypto'
import { visualizer } from 'rollup-plugin-visualizer'

const projectRoot = import.meta.dirname

const writeBuildId = (): Plugin => ({
  name: 'koel:build-id',
  apply: 'build',
  generateBundle(_options, bundle) {
    const buildId = createHash('sha256').update(Object.keys(bundle).sort().join('\n')).digest('hex').slice(0, 16)
    this.emitFile({ type: 'asset', fileName: 'build-id', source: buildId })
    // Go embeds public/build, and a checkout without a build has only this file in it.
    this.emitFile({ type: 'asset', fileName: '.gitkeep', source: '' })
  },
})

export default defineConfig({
  staged: {
    'resources/assets/**/*.{js,ts,css,pcss,vue}': ['vp check --fix'],
  },
  fmt: {
    semi: false,
    singleQuote: true,
    arrowParens: 'avoid',
    printWidth: 120,
    objectWrap: 'preserve',
    ignorePatterns: ['resources/assets/css/vendor/**', 'resources/assets/js/visualizers/**'],
  },
  lint: {
    plugins: ['typescript', 'vue', 'import'],
    categories: {
      correctness: 'error',
      suspicious: 'warn',
      pedantic: 'off',
      nursery: 'off',
      style: 'off',
      perf: 'warn',
      restriction: 'off',
    },
    rules: {
      'no-case-declarations': 'off',
      'no-new': 'off',
      'no-shadow': 'off',
      'no-unused-expressions': 'off',
      'no-unassigned-import': 'off',
      'no-await-in-loop': 'off',
      'typescript/ban-ts-comment': 'off',
      'no-unsafe-type-assertion': 'off',
      'no-unnecessary-type-assertion': 'off',
      'no-unnecessary-type-arguments': 'off',
      'no-unnecessary-type-parameters': 'off',
      'no-floating-promises': 'off',
      'unbound-method': 'off',
      'restrict-template-expressions': 'off',
      'no-redundant-type-constituents': 'off',
      'no-duplicate-type-constituents': 'off',
      'no-base-to-string': 'off',
      'await-thenable': 'off',
    },
    ignorePatterns: [
      'resources/assets/tsconfig.json',
      'resources/assets/css/vendor/**',
      'resources/assets/js/visualizers/**',
    ],
    options: {
      typeAware: true,
      // TODO: enable typeCheck once tsgolint supports tsconfig paths resolution
      // typeCheck: true,
    },
  },
  plugins: [
    vue(),
    tailwindcss(),
    ...(process.env.VITEST
      ? []
      : [
          laravel({
            input: ['resources/assets/js/app.ts', 'resources/assets/js/remote/app.ts'],
            refresh: true,
          }),
          writeBuildId(),
          visualizer({
            filename: 'stats.html',
          }),
        ]),
  ],
  build: {
    cssMinify: 'esbuild',
    assetsInlineLimit: 0,
    license: { fileName: 'licenses.md' },
  },
  resolve: {
    alias: {
      '@': resolve(projectRoot, './resources/assets/js'),
      '@modules': resolve(projectRoot, './node_modules'),
      lodash: 'lodash-es',
    },
  },
  test: {
    environment: 'jsdom',
    pool: 'vmThreads',
    vmMemoryLimit: '300MB',
    setupFiles: resolve(projectRoot, './resources/assets/js/__tests__/setup.ts'),
    server: {
      deps: {
        cacheDir: resolve(projectRoot, 'node_modules/.vitest'),
      },
    },
  },
})
