import { api, type AdminConfig, type ToolSettings } from './api';
import { useState, type ReactNode } from 'react';
import type {ToolSection} from './config-draft';
import WebSettings from './WebSettings';
import MCPSettings from './MCPSettings';

// 工具配置按功能区域拆分，修改与保存范围跟随当前区域，避免其他工具未填写的输入影响本次操作。
export default function ToolsPanel({value,changed,secretField,revision,blocked,generated,section,sectionChanged,savedTools,searchKeyReady,pendingSecrets}:{savedTools:ToolSettings;searchKeyReady:boolean;pendingSecrets:string[];section:ToolSection;sectionChanged:(v:ToolSection)=>void;value:ToolSettings;changed:(value:ToolSettings)=>void;secretField:(name:string,label:string)=>ReactNode;revision:string;blocked:boolean;generated:(value:AdminConfig)=>void}) {
 const [error,setError]=useState(''),[busy,setBusy]=useState(false);
 const set=(patch:Partial<ToolSettings>)=>changed({...value,...patch});
 const maps=value.maps??{tianditu_enabled:false,tianditu_attribution:'',xyz_base_url:'',xyz_attribution:'',xyz_max_zoom:18};
 const setMaps=(patch:Partial<typeof maps>)=>set({maps:{...maps,...patch}});
 const notify=(patch:Partial<ToolSettings['notifications']>)=>set({notifications:{...value.notifications,...patch}});
 return <div>
  <div className="admin-section-heading"><div><h2>工具与通知</h2><p>选择需要的能力，完成当前页设置后保存。每个分类单独保存，其他草稿会保留。</p></div></div>
  {error&&<p className="admin-alert error">{error}</p>}
  <nav className="catalog-nav tool-section-nav" aria-label="工具设置分类">{([['search','联网与浏览器'],['maps','地图服务'],['notifications','消息通知'],['mcp','MCP 工具'],['advanced','高级设置']] as [ToolSection,string][]).map(([id,label])=><button type="button" key={id} aria-pressed={section===id} onClick={()=>sectionChanged(id)}>{label}</button>)}</nav>
  <div className="tool-settings-section" hidden={section!=='search'}>
   <WebSettings value={value.search} saved={savedTools.search} toolsEnabled={value.enabled} connections={savedTools.mcp} keyReady={searchKeyReady} changed={search=>set({search})} blocked={blocked} secretField={secretField}/>
  </div>
  <div className="tool-settings-section map-services" hidden={section!=='maps'}>
    <h3>手机内置图源</h3>
    <p className="hint">手机在「我的 → 应用设置 → 地图来源」选择免密钥图源。OpenStreetMap、OpenTopoMap 提供街道与地形，<a href="https://openmaps.fr/tile-usage-policy.html" target="_blank" rel="noreferrer">OpenMaps.fr</a> 的户外图和 <a href="https://cloudless.eox.at/license-non-commercial" target="_blank" rel="noreferrer">EOxCloudless</a> 的卫星图供非商业使用。</p>
    <section>
      <h3>天地图 · 国内街道与影像</h3>
      <label className="admin-checkbox"><input type="checkbox" checked={maps.tianditu_enabled} onChange={e=>setMaps({tianditu_enabled:e.target.checked})}/><span><strong>启用天地图</strong><small>由栖伴后端请求底图和中文标注。启用并保存密钥后，手机可选择两种图层。</small></span></label>
      {secretField('PARTNER_TOOL_TIANDITU_KEY','天地图服务端密钥（tk）')}
      <p className="hint">在 <a href="https://lbs.tianditu.gov.cn/" target="_blank" rel="noreferrer">天地图开发资源</a> 申请服务端密钥，确认地图服务权限与配额。</p>
      <label>补充署名或审图号<input maxLength={100} placeholder="按当前服务授权要求填写" value={maps.tianditu_attribution} onChange={e=>setMaps({tianditu_attribution:e.target.value})}/></label>
    </section>
    <section>
      <h3>自建地图 · XYZ</h3>
      <p className="hint">手机直连 256 像素的 Web Mercator 图源。地址留空即可关闭，不要填写密钥。</p>
      <label>地图地址前缀<input type="url" placeholder="https://maps.example.org/styles/basic/256" value={maps.xyz_base_url} onChange={e=>setMaps({xyz_base_url:e.target.value})}/><span className="hint">自动追加 /{'{z}/{x}/{y}'}.png。使用 HTTPS 或局域网私有 IPv4 的 HTTP 地址。</span></label>
      <div className="two-columns">
        <label>地图版权署名<input maxLength={100} placeholder="按数据和样式授权填写" value={maps.xyz_attribution} onChange={e=>setMaps({xyz_attribution:e.target.value})}/></label>
        <label>最大缩放级别<input type="number" min={2} max={19} value={maps.xyz_max_zoom||''} onChange={e=>setMaps({xyz_max_zoom:Number(e.target.value)})}/></label>
      </div>
    </section>
  </div>
  <div className="tool-settings-section" hidden={section!=='notifications'}><h3>应用消息渠道</h3><p>本页用于生活事件关心与费用提示。日程到点提醒只由目标系统日历执行，不依赖本页配置。</p><details className="advanced-fields"><summary>连接自有通知服务（Webhook）</summary><p className="hint">只在你已经部署通知接收服务时填写。</p>
  <label>Webhook 接收地址<input placeholder="https://notify.example.com/partner" value={value.notifications.webhook_url} onChange={e=>notify({webhook_url:e.target.value})}/></label>
  <label>Webhook 令牌引用<input placeholder="PARTNER_TOOL_NOTIFICATION_KEY" value={value.notifications.webhook_key_env} onChange={e=>notify({webhook_key_env:e.target.value})}/></label>
  {secretField(value.notifications.webhook_key_env,'Webhook Bearer 令牌')}
  </details><h3>免打扰时段</h3><div className="two-columns"><label>页面外免打扰开始<input type="time" value={value.notifications.quiet_start} onChange={e=>notify({quiet_start:e.target.value})}/></label><label>免打扰结束<input type="time" value={value.notifications.quiet_end} onChange={e=>notify({quiet_end:e.target.value})}/></label></div><p className="hint">两项留空表示关闭；只延后页面外通知，站内记录仍按时创建。</p>
  <details className="advanced-fields"><summary>浏览器推送（Web Push）</summary><p className="hint">生成密钥后，可在客户端设置中订阅关心与费用通知；需要浏览器授权与安全访问，不用于日程提醒。</p><label>Web Push 公钥<input value={value.notifications.push_public_key} onChange={e=>notify({push_public_key:e.target.value})}/></label>
  <label>Web Push 私钥引用<input placeholder="PARTNER_TOOL_WEB_PUSH_PRIVATE_KEY" value={value.notifications.push_private_key_env} onChange={e=>notify({push_private_key_env:e.target.value})}/></label>
  {secretField(value.notifications.push_private_key_env,'Web Push 私钥')}
  <label>VAPID 联系地址<input placeholder="mailto:you@example.com" value={value.notifications.push_subject} onChange={e=>notify({push_subject:e.target.value})}/></label>
  <button type="button" className="button secondary" disabled={blocked||busy||!!value.notifications.push_public_key} onClick={async()=>{setBusy(true);setError('');try{generated(await api<AdminConfig>('/admin/push/keys','POST',{revision}));}catch(e){setError((e as Error).message);}finally{setBusy(false);}}}>生成并保存 Web Push 密钥</button><p className="hint">生成操作不会代替保存当前草稿；密钥不回显。设备在客户端设置中订阅通知。</p>
  </details></div><div className="tool-settings-section" hidden={section!=='mcp'}><MCPSettings value={value.mcp} saved={savedTools.mcp} pendingSecrets={pendingSecrets} changed={mcp=>set({mcp})} secretField={secretField} blocked={blocked}/>
  </div><div className="tool-settings-section" hidden={section!=='advanced'}><h3>时间与执行限制</h3><p className="hint">默认值适合个人使用，只在需要时修改。</p>  <div className="two-columns"><label>用户时区<input value={value.timezone} onChange={e=>set({timezone:e.target.value})}/><span className="hint">IANA 时区，例如 Asia/Shanghai。日程时间解析与工具规划使用此时区。</span></label><label>每轮最多调用工具数<input type="number" min={1} max={8} value={value.max_calls} onChange={e=>set({max_calls:Number(e.target.value)})}/></label></div>
  <div className="two-columns"><label>工具超时（秒）<input type="number" min={3} max={120} value={value.timeout_seconds} onChange={e=>set({timeout_seconds:Number(e.target.value)})}/></label><label>重启后逾期补发窗口（秒）<input type="number" min={60} max={604800} value={value.catch_up_seconds} onChange={e=>set({catch_up_seconds:Number(e.target.value)})}/><span className="hint">用于后台关心与费用消息；不参与系统日历到点提醒。</span></label></div>
</div><div className="tool-auto-use" hidden={section==='maps'}>  <label className="admin-checkbox"><input type="checkbox" checked={value.enabled} onChange={e=>set({enabled:e.target.checked})}/><span><strong>允许助手在聊天中使用工具</strong><small>控制聊天中的 MCP、搜索和日程调用。图片、视频、音频生成由功能模型单独控制。</small></span></label>
</div>
 </div>;
}
