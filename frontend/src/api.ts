export * from "../../shared/contracts.ts";
import type { Message, ImageInput, StreamEvent } from "../../shared/contracts.ts";
import type {ModelTask} from '../../shared/contracts.ts';
import {awaitModelTask} from '../../shared/model-tasks.ts';

export class ApiError extends Error {
  readonly status: number;
  constructor(message: string, status = 0) { super(message); this.status = status; }
}

export async function login(token: string) {
  const response = await checked(await fetch('/api/auth/session', {method:'POST', credentials:'same-origin', headers:{'Content-Type':'application/json',Authorization:'Bearer '+token},body:JSON.stringify({mode:'browser'})}));
  sessionStorage.removeItem('partner-access-token');
  return response.json() as Promise<{authenticated:boolean;expires_at:string}>;
}
// 恢复浏览器登录状态后再请求个人数据，认证失效时由上层统一引导重新连接。
export async function restoreLogin() {
  const fragment = new URLSearchParams(location.hash.slice(1));
  const ticket=fragment.get('connect');
  if(ticket) { history.replaceState({},'',location.pathname+location.search); await login(ticket); }
  else {const old=sessionStorage.getItem('partner-access-token');if(old)await login(old);}
}
export async function logout() {
  await checked(await fetch('/api/auth/session',{method:'DELETE',credentials:'same-origin',headers:headers(false)}));
  sessionStorage.removeItem('partner-access-token');
}

function headers(json = true): HeadersInit {
  const token = sessionStorage.getItem('partner-access-token');
  return { ...(json ? { 'Content-Type': 'application/json' } : {}),
    ...(token ? { Authorization: `Bearer ${token}` } : {}) };
}

// 统一识别非成功响应，保留 HTTP 状态供上层区分需要登录和普通业务错误。
async function checked(response: Response): Promise<Response> {
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    const detail = body.detail;
    const message = typeof detail === 'string' ? detail
      : Array.isArray(detail) ? detail.map((item: { msg: string }) => item.msg).join('；')
        : `请求未完成（HTTP ${response.status}）`;
    throw new ApiError(message, response.status);
  }
  return response;
}

export async function api<T>(path: string, method = 'GET', value?: unknown, signal?: AbortSignal): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`/api${path}`, { method, headers: headers(),
      body: value === undefined ? undefined : JSON.stringify(value), signal });
  } catch { throw new ApiError('暂时无法连接后端，请确认服务已启动。'); }
  await checked(response);
  if (response.status === 204) return undefined as T;
  return response.json();
}

// 使用可取消的 POST 流提交本轮输入，事件按抵达顺序交给页面，已展示的片段在断线时仍应保留。
export async function chatStream(conversationId: string, content: string,
  signal: AbortSignal, onEvent: (event: StreamEvent) => void, images: ImageInput[] = [], mode: 'chat'|'image' = 'chat',avatarView='') {
  let response: Response;
  try {
    response = await checked(await fetch(`/api/conversations/${conversationId}/messages`+(avatarView?'?avatar_view='+encodeURIComponent(avatarView):''), {
      method: 'POST', headers: headers(), body: JSON.stringify({ content, images, mode }), signal,
    }));
  } catch (error) {
    if ((error as Error).name === 'AbortError' || error instanceof ApiError) throw error;
    throw new ApiError('流式连接中断，已收到的回复会保留。');
  }
  const reader = response.body?.getReader();
  if (!reader) throw new ApiError('浏览器未能建立流式连接。');
  const decoder = new TextDecoder();
  let buffer = '', finished = false;
  const consume = () => {
    buffer = buffer.replace(/\r\n/g, '\n');
    let boundary: number;
    while ((boundary = buffer.indexOf('\n\n')) >= 0) {
      const frame = buffer.slice(0, boundary);
      buffer = buffer.slice(boundary + 2);
      const lines = frame.split('\n');
      const event = lines.find(line => line.startsWith('event:'))?.slice(6).trim();
      const data = lines.filter(line => line.startsWith('data:')).map(line => line.slice(5).trimStart()).join('\n');
      if (event && data) {
        onEvent({ event, data: JSON.parse(data) } as StreamEvent);
        if (event === 'done') finished = true;
      }
    }
  };
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      // UTF-8 字符和完整事件都可能跨越网络数据块，解码器维护字节边界，缓冲区维护事件边界。
      buffer += decoder.decode(value, { stream: true });
      consume();
    }
    // 流关闭时先取出解码器剩余内容，再判断是否收到明确的结束事件，防止截断被误报为完成。
    buffer += decoder.decode();
    consume();
    if (!finished) throw new ApiError('连接已中断，已收到的回复会保留。');
  } catch (error) {
    if ((error as Error).name === 'AbortError' || error instanceof ApiError) throw error;
    throw new ApiError('流式连接中断，已收到的回复会保留。');
  } finally { reader.releaseLock(); }
}

export async function transcribeAudio(audio: Blob, signal: AbortSignal, conversationId = '') {
 const form = new FormData();
 form.append('file', audio, 'recording');
 if(conversationId)form.append('conversation_id',conversationId);
 const response = await checked(await fetch('/api/voice/transcriptions', { method: 'POST', headers: {...headers(false),Prefer:'respond-async'}, body: form, signal }));
 if(response.status===202){
  const task=await response.json() as ModelTask;
  try{return await awaitModelTask(task,async id=>(await checked(await fetch(`/api/voice/tasks/${encodeURIComponent(id)}`,{headers:headers(false),signal}))).json(),signal);}
  catch(e){if(signal.aborted)void fetch(`/api/voice/tasks/${encodeURIComponent(task.id)}/cancel`,{method:'POST',headers:headers(),body:'{}'}).catch(()=>{});throw e;}
 }
 return (await response.json() as { text: string }).text;
}
export async function synthesizeAudio(text: string, signal: AbortSignal, conversationId = '') {
 const response = await checked(await fetch('/api/voice/speech', { method: 'POST', headers: headers(), body: JSON.stringify({ text, conversation_id: conversationId }), signal }));
 return response.blob();
}

export async function messageAudio(id:string,signal:AbortSignal):Promise<Blob>{
 const response=await checked(await fetch(`/api/messages/${encodeURIComponent(id)}/audio`,{headers:headers(false),signal}));
 return response.blob();
}

export async function attachmentBlob(id:string,signal:AbortSignal):Promise<Blob>{
 const response=await checked(await fetch(`/api/attachments/${encodeURIComponent(id)}`,{headers:headers(false),signal}));
 const length=Number(response.headers.get('Content-Length')||0);if(length>32*1024*1024)throw new Error('附件超过32MiB');return response.blob();
}
