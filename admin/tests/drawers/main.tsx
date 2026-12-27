import {useState} from 'react';
import {createRoot} from 'react-dom/client';
import ModelCatalogPanel from '../../src/ModelCatalogPanel';
import BiographyPanel from '../../src/BiographyPanel';
import {blankBiography} from '../../../shared/biography';
import '../../../frontend/src/styles.css';
import '../../../frontend/src/ui-theme.css';
import '../../src/admin.css';
import '../../src/catalog.css';
import '../../src/companion-library.css';
function TestApp(){
 const [page,setPage]=useState<'apis'|'models'|'protocols'|'bindings'|'routers'|'biography'>('apis');
 const [secrets,setSecrets]=useState<Record<string,string|null>>({});
 const [count,setCount]=useState(0);
 const [library,setLibrary]=useState({active_id:'',profiles:[{id:'bio-test',title:'TEST-人物生平',content:{...blankBiography(),name:'合成人物'},reviewed:false,created_at:'',updated_at:''}]});
 const done=()=>setCount(v=>v+1);
 return <main className="admin-app" style={{padding:32,maxWidth:1200,margin:'auto'}}><h1>TEST-MAP 抽屉隔离验收</h1><p>本页仅使用合成数据，不连接正式后端。</p><nav style={{display:'flex',gap:24,margin:'24px 0'}}>{[['apis','服务连接'],['models','模型列表'],['protocols','协议配置'],['bindings','用途绑定'],['routers','模型路由'],['biography','人物生平']].map(([id,label])=><button type="button" key={id} onClick={()=>setPage(id as typeof page)}>{label}</button>)}</nav><p>保存完成次数：{count} · 待保存密钥：{Object.keys(secrets).length}</p>
 {page==='biography'?<BiographyPanel library={library} revision="test" blocked={false} active committed={v=>{setLibrary(v.settings.biographies!);done();}}/>:<ModelCatalogPanel page={page} navigate={setPage} fileRevision="test" blocked={false} secretDraft={secrets} restoreSecretDraft={setSecrets} pendingSecrets={Object.keys(secrets)} secretsDirty={Object.keys(secrets).length>0} discardSecrets={names=>setSecrets(v=>names?Object.fromEntries(Object.entries(v).filter(([k])=>!names.includes(k))):{})} saved={done} beforeSave={async(names)=>{await fetch('/__test/secrets',{method:'POST',body:JSON.stringify({names:names?.filter(n=>n in secrets)||[]})});setSecrets(v=>Object.fromEntries(Object.entries(v).filter(([k])=>!names?.includes(k))));}} secretField={(name,label)=><label>{label}<input type="password" value={secrets[name]||''} onChange={e=>setSecrets(v=>{const next={...v};if(e.target.value)next[name]=e.target.value;else delete next[name];return next;})}/></label>}/>}
 </main>;
}
createRoot(document.getElementById('root')!).render(<TestApp/>);
