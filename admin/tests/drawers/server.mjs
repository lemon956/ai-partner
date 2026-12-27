import {createServer} from '../../node_modules/vite/dist/node/index.js';
import react from '../../node_modules/@vitejs/plugin-react/dist/index.js';
import {writeFile,readFile,mkdir} from 'node:fs/promises';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
const fixture=fileURLToPath(new URL('.',import.meta.url)),root=path.resolve(fixture,'../../..');
const stateFile=path.join(root,'.build/drawer-browser-state.json');await mkdir(path.dirname(stateFile),{recursive:true});
const op={capability:'chat',protocol_adapter:'openai.chat_completions',adapter_version:1,invocation:'server_stream',invocations:['request_response','server_stream'],parameters:{model_id:'test-model'}};
const model={id:'test-model',name:'TEST-模型',kind:'generation',endpoint_id:'test-api',operations:{chat:op},model:'test-model',enabled:true,adapter:'explicit',base_url:'',api_key_env:'',capabilities:['chat'],temperature:0.7,max_output_tokens:2048,context_window:32768,embedding_version:'1',voice:'',language:'',response_format:'mp3'};
const endpoint={id:'test-api',name:'TEST-服务',adapter:'volcengine_ark',enabled:true,base_url:'https://example.invalid/v1',auth:{type:'bearer',secret_ref:'PARTNER_MODEL_TEST'},api_key_env:'PARTNER_MODEL_TEST'};
let catalog={revision:1,endpoints:[endpoint],models:[model],bindings:{chat:{model_id:model.id,operation:'chat',invocation:'server_stream'},memory:{model_id:model.id,operation:'chat',invocation:'request_response'},summary:{model_id:''},tools:{model_id:''}},protocol_compatibilities:[{id:'test-custom',name:'TEST-协议',driver:'openai.chat_completions',version:1}]};
const driver={id:'openai.chat_completions',name:'文字对话 Chat Completions',driver:'openai.chat_completions',version:1,capabilities:['chat','vision'],invocations:['request_response','server_stream'],transport:'http',framing:'json/sse',paths:{chat:'/chat/completions'},model_field:'model_id',description:'隔离测试驱动',fields:[{path:'parameters.model_id',label:'供应商模型 ID',type:'text',required:true}]};
const options={drivers:[driver],adapters:[driver],models:[{id:'siliconflow',name:'TEST-可选服务预设',description:'合成预设',docs_url:'https://example.invalid',endpoint:{...endpoint,id:'preset',name:'TEST-预设服务'},models:[{...model,id:'preset-model',name:'TEST-预设模型',endpoint_id:'preset'}]}]};
let writes=[],library={active_id:'',profiles:[{id:'bio-test',title:'TEST-人物生平',content:{name:'合成人物',gender:'',age:0,occupation:'',hometown:'',residence:'',background:'',education:'',traits:[],values:[],interests:[],habits:[],goals:[],speaking_style:'',relationships:[],milestones:[]},reviewed:false,created_at:'',updated_at:''}]};
if(process.argv.includes('--resume')){try{const previous=JSON.parse(await readFile(stateFile,'utf8'));catalog=previous.catalog;writes=previous.writes;if(previous.library?.profiles?.length)library=previous.library;}catch{}}

const snapshot=()=>writeFile(stateFile,JSON.stringify({catalog,writes,library},null,2));
await snapshot();
const server=await createServer({configFile:false,root:fixture,cacheDir:path.join(root,'.build/drawer-vite-cache'),plugins:[react(),{name:'fixture-api',configureServer(server){server.middlewares.use(async(req,res,next)=>{const url=new URL(req.url,'http://fixture');if(!url.pathname.startsWith('/api/')&&!url.pathname.startsWith('/__test/'))return next();let text='';for await(const chunk of req)text+=chunk;const body=text?JSON.parse(text):{};let value;
 if(url.pathname==='/api/admin/catalog'){if(req.method==='PUT'){if(body.models.some(m=>m.name==='TEST-保存失败')){res.statusCode=422;value={detail:'合成保存失败，请修改后重试'};writes.push({path:url.pathname,status:422});}else{catalog={...body,revision:catalog.revision+1};writes.push({path:url.pathname,status:200});value=catalog;}}else value=catalog;}
 else if(url.pathname==='/api/admin/routing/preview')value={roles:{}};
 else if(url.pathname==='/api/admin/service-presets')value=options;
 else if(url.pathname==='/__test/secrets'){writes.push({path:url.pathname,names:body.names});value={ok:true};}
 else if(url.pathname==='/api/admin/volcengine/models/discover')value={discovery_id:'test-discovery',endpoint_id:'test-api',revision:catalog.revision,models:[{id:'discovered-model',name:'TEST-探测模型',domain:'test',status:'ready',capabilities:['chat'],context_window:32000,max_output_tokens:2048,already_added:false,addable:true}],truncated:false};
 else if(url.pathname==='/api/admin/volcengine/models/import'){catalog.models.push({...model,id:'discovered-model',name:'TEST-探测模型'});catalog.revision++;writes.push({path:url.pathname,status:200});value={catalog,added:['discovered-model']};}
 else if(url.pathname==='/api/admin/biographies'){const entry={id:body.id,title:body.title,content:body.content,reviewed:false,created_at:'',updated_at:''};library.profiles=[...library.profiles.filter(p=>p.id!==body.id),entry];writes.push({path:url.pathname,action:body.action});value={settings:{biographies:library}};}
 else {res.statusCode=404;value={detail:'fixture route unavailable'};}
 await snapshot();res.setHeader('Content-Type','application/json');res.end(JSON.stringify(value));});}}],resolve:{dedupe:['react','react-dom','lucide-react']},server:{host:'127.0.0.1',port:18372,fs:{allow:[root]}}});
await server.listen();const address=server.httpServer.address();await writeFile(path.join(root,'.build/drawer-browser-url.txt'),`http://127.0.0.1:${address.port}`);console.log(`UI fixture http://127.0.0.1:${address.port}`);
