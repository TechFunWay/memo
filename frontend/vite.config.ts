import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  base: process.env.VITE_BASE_PATH || "/",
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  build: {
    // 输出目录
    outDir: 'dist',
    // 不生成空目录
    emptyOutDir: true,
    // 资源目录
    assetsDir: 'assets',
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8905',
        changeOrigin: true,
      },
      // 开发态上传图片同样走 /uploads，不代理会落到 Vite 的 SPA 兜底页面。
      '/uploads': {
        target: 'http://localhost:8905',
        changeOrigin: true,
      },
    },
  },
})
