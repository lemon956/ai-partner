export type ClientPreferences={fontSize:number;autoScroll:boolean;notificationBanners:boolean;liveCaptions:boolean;bargeIn:boolean;sendShortcut:'enter'|'ctrl_enter'};
export const CLIENT_PREFERENCES_KEY='partner-client-preferences-v1';
export const defaultClientPreferences:ClientPreferences={fontSize:16,autoScroll:true,notificationBanners:true,liveCaptions:true,bargeIn:true,sendShortcut:'enter'};
export function normalizeClientPreferences(input:unknown):ClientPreferences {
 const value=input&&typeof input==='object'?input as Record<string,unknown>:{};
 const result={...defaultClientPreferences};
 if(typeof value.fontSize==='number'&&Number.isFinite(value.fontSize))result.fontSize=Math.min(24,Math.max(14,Math.round(value.fontSize)));
 for(const key of ['autoScroll','notificationBanners','liveCaptions','bargeIn'] as const)if(typeof value[key]==='boolean')result[key]=value[key];
 if(value.sendShortcut==='ctrl_enter')result.sendShortcut='ctrl_enter';
 return result;
}
