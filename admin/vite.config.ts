import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';
// 管理后台部署在独立路径下，开发代理与构建资源地址需要保持该路径前缀。
export default defineConfig({base:'/admin/',plugins:[react()],resolve:{dedupe:['react','react-dom','lucide-react']},server:{port:5175,strictPort:true,proxy:{'/api':process.env.PARTNER_API_TARGET??'http://127.0.0.1:8000'}}});
