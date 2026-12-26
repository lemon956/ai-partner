export type ClientPreferences={
 theme:'charcoal'|'sky';
 scenery:boolean;
 fontSize:number;autoScroll:boolean;notificationBanners:boolean;liveCaptions:boolean;bargeIn:boolean;sendShortcut:'enter'|'ctrl_enter'};
export const CLIENT_PREFERENCES_KEY='partner-client-preferences-v1';
export const defaultClientPreferences:ClientPreferences={
 theme:'charcoal',scenery:true,fontSize:16,autoScroll:true,notificationBanners:true,liveCaptions:true,bargeIn:true,sendShortcut:'enter'};
// 为旧版或不完整的浏览器偏好补齐默认值，保证新加的设置项首次读取时有明确行为。
export function normalizeClientPreferences(input:unknown):ClientPreferences {
 const value=input&&typeof input==='object'?input as Record<string,unknown>:{};
 const result={...defaultClientPreferences};
 if(typeof value.fontSize==='number'&&Number.isFinite(value.fontSize))result.fontSize=Math.min(24,Math.max(14,Math.round(value.fontSize)));
 if(value.theme==='sky')result.theme='sky';
 for(const key of ['scenery','autoScroll','notificationBanners','liveCaptions','bargeIn'] as const)if(typeof value[key]==='boolean')result[key]=value[key];
 if(value.sendShortcut==='ctrl_enter')result.sendShortcut='ctrl_enter';
 return result;
}
