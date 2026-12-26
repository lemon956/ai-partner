import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// 桌面客户端单独提供推送脚本和音频处理器，开发时把同源接口请求转发到 Go 服务。
export default defineConfig({
  publicDir: 'desktop-public',
  plugins: [react()],
  server: {
    port: 5173,
    strictPort: true,
    proxy: { '/api': process.env.PARTNER_API_TARGET ?? 'http://127.0.0.1:8000' },
  },
});
