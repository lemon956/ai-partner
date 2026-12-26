export type ConnectionMode='lan'|'ip'|'https';
export type ServerAddressForm={mode:ConnectionMode;host:string;port:string;path:string;httpsURL:string};
// 把用户输入整理为可复用的服务根地址，统一校验协议和主机信息。
export function normalizeServerURL(value:string):string {
 let text=value.trim().replace(/\/+$/,'');
 if(text.endsWith('/api'))text=text.slice(0,-4);
 const match=/^(https?):\/\/(\[[0-9a-fA-F:]+\]|[a-zA-Z0-9.-]+)(?::([0-9]{1,5}))?(\/[^\s?#]*)?$/.exec(text);
 if(!match||text.includes('@')||/[\\\u0000-\u001f]/.test(text)||(match[3]&&(Number(match[3])<1||Number(match[3])>65535)))throw new Error('请输入不含账号、密码或查询参数的 HTTP(S) 服务地址。');
 if(/^\d+(\.\d+){3}$/.test(match[2])&&match[2].split('.').some(n=>Number(n)>255))throw new Error('IPv4 地址每段须为0–255。');
 let decoded='';try{decoded=decodeURIComponent(match[4]||'');}catch{throw new Error('服务地址路径编码无效。');}
 if(decoded.split('/').some(p=>p==='.'||p==='..')||/[\\\u0000-\u001f]/.test(decoded))throw new Error('服务地址不能包含相对路径或控制字符。');
 return text;
}
export function serverURLFromForm(value:ServerAddressForm):string {
 if(value.mode==='https'){
  const result=normalizeServerURL(value.httpsURL);
  if(!result.startsWith('https://'))throw new Error('HTTPS 连接请填写以 https:// 开头的完整地址。');
  return result;
 }
 const host=value.host.trim();
 if(!host||/[\s/@?#\\]/.test(host))throw new Error('请单独填写主机名或 IP，不包含协议和端口。');
 if(value.mode==='ip'&&!/^\d+(\.\d+){3}$/.test(host)&&!/^\[[0-9a-fA-F:]+\]$/.test(host))throw new Error('IP连接请填写IPv4地址，或带方括号的IPv6地址。');
 const port=value.port.trim();
 if(!/^\d{1,5}$/.test(port)||Number(port)<1||Number(port)>65535)throw new Error('端口须为1–65535。');
 const path=value.path.trim();
 if(path&&!path.startsWith('/'))throw new Error('反向代理路径须以 / 开头，通常留空。');
 return normalizeServerURL('http://'+host+':'+port+path);
}
// 从已保存的地址恢复表单模式与各字段，便于修改后再保存。
export function serverAddressForm(baseURL:string):ServerAddressForm {
 const empty:ServerAddressForm={mode:'lan',host:'',port:'8000',path:'',httpsURL:''};
 if(!baseURL)return empty;
 try{
  const text=normalizeServerURL(baseURL),match=/^(https?):\/\/(\[[^\]]+\]|[^/:]+)(?::(\d+))?(\/.*)?$/.exec(text);
  if(!match)return empty;
  const host=match[2],privateHost=/^(10\.|192\.168\.|127\.|172\.(1[6-9]|2\d|3[01])\.)/.test(host)||!/^\d+(\.\d+){3}$/.test(host);
  return{mode:match[1]==='https'?'https':privateHost?'lan':'ip',host,port:match[3]||(match[1]==='https'?'443':'80'),path:match[4]||'',httpsURL:match[1]==='https'?text:''};
 }catch{return empty;}
}
