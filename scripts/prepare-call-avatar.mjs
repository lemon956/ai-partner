// 将移动端使用的形象渲染页及依赖打进本地资源，运行时无需访问远程网页。
// Local Android and HarmonyOS builds. No CDN or remote page at runtime.
import {createHash} from 'node:crypto'
import {build} from '../frontend/node_modules/vite/dist/node/index.js'
import {copyFile,mkdir,readFile,writeFile,rm} from 'node:fs/promises'
import {fileURLToPath} from 'node:url'
const root=fileURLToPath(new URL('../',import.meta.url))
const dir=root+'.build/call-assets/portrait/'
await mkdir(dir,{recursive:true})
await build({configFile:false,publicDir:false,build:{outDir:dir,emptyOutDir:true,
  lib:{entry:root+'frontend/src/avatar/native.ts',name:'PartnerPortrait',formats:['iife'],fileName:()=>'portrait.js'}}})
// 复制内置模型、提示词与依赖许可证，文件名需和两端加载器引用保持一致。
const presets=['sprout.glb','prompt.txt']
for(const file of presets)await copyFile(root+'frontend/src/avatar/'+file,dir+file)
for(const pkg of ['three','fflate'])await copyFile(root+'frontend/node_modules/'+pkg+'/LICENSE',dir+pkg+'-LICENSE')
let room=await readFile(root+'frontend/src/avatar/room.css','utf8')
for(const name of ['window.svg','lamplight.svg']) {
  const image=await readFile(root+'frontend/src/avatar/'+name)
  room=room.replace('./'+name,'data:image/svg+xml;base64,'+image.toString('base64'))
}
await writeFile(dir+'index.html',`<!DOCTYPE html><html><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,user-scalable=no">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self'; connect-src 'self' blob:; img-src blob: data:; style-src 'unsafe-inline'">
<style>
${room}
body{position:relative}html,body,canvas{width:100%;height:100%;margin:0;overflow:hidden}canvas{display:block;mask-image:linear-gradient(#000 85%,transparent)}</style></head>
<body><canvas></canvas><script src="/portrait.js"></script></body></html>`)

// 鸿蒙离线页只允许预先生成的渲染代码运行，用户导入的模型作为数据载入。
// Rawfile HTML runs offline with network and filesystem access switched off.
// Only the generated renderer is allowed to run, never code from a model file.
if(process.argv.includes('--harmony')){
  const target=root+'.build/harmony-assets/portrait/'
  // This directory is exclusively generated. Retired assets must not ship.
  await rm(target,{recursive:true,force:true})
  await mkdir(target,{recursive:true})
  const script=(await readFile(dir+'portrait.js','utf8')).replace(/<\/script/gi,'<\\/script').replace(/\r\n/g,'\n')
  const digest=createHash('sha256').update(script).digest('base64')
  const page=(await readFile(dir+'index.html','utf8'))
    .replace("script-src 'self'; connect-src 'self' blob:", "script-src 'sha256-"+digest+"'; connect-src blob:")
    .replace('<canvas>', '<canvas data-bridge="port">')
    .replace('<script src="/portrait.js"></script>',()=>'<script>'+script+'</script>')
  await writeFile(target+'index.html',page)
  for(const f of [...presets,'three-LICENSE','fflate-LICENSE'])await copyFile(dir+f,target+f)
}
