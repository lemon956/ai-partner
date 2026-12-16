import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';
export default defineConfig({base:'/admin/',plugins:[react()],resolve:{dedupe:['react','react-dom','lucide-react']},server:{port:5175,strictPort:true,proxy:{'/api':process.env.PARTNER_API_TARGET??'http://127.0.0.1:8000'}}});
