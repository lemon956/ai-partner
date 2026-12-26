// 系统日历事件保存服务端版本和目标信息，设备端同步结果通过关联标识核对。
export type CalendarEvent = { id:string;title:string;description:string;starts_at:string;ends_at:string;timezone:string;location:string;target:string;idempotency_key:string;version:number;external_id:string;sync_state:string;sync_error:string;status:string;remind_before_minutes?:number };
export type DeviceCalendar = { id:string;name:string;writable:boolean;supports_reminders?:boolean;default?:boolean;account_type?:string };
export type Device = { id:string;name:string;platform:string;capabilities:string[];calendars:DeviceCalendar[];last_seen_at:string };
export type Notice = {origin?:string;conversation_id?:string;id:string;reminder_id:string;title:string;body:string;scheduled_at:string;created_at:string;read:boolean;delayed:boolean;deliveries:{id:string;channel:string;state:string;attempts:number;error:string}[]};
export function requestKey(prefix:string):string{return prefix+'-'+Date.now()+'-'+Math.floor(Math.random()*1000000000);}
export function displayTime(value:string|null,zone=''):string { if(!value)return '等待事件'; try{return new Intl.DateTimeFormat('zh-CN',{timeZone:zone||undefined,dateStyle:'medium',timeStyle:'short'}).format(new Date(value))+(zone?' · '+zone:'');}catch{return value+(zone?' · '+zone:'');} }
export const syncStates:Record<string,string>={local:'旧本地记录，尚未写入系统',pending:'等待设备同步',synced:'目标日历已确认写入',failed:'同步失败'};

// 将绝对时刻转换为指定时区中的表单日期与时间，避免直接截取 UTC 字符串导致日期偏移。
export function dateParts(value:string,zone:string):{date:string;time:string}{
 const parts=new Intl.DateTimeFormat('en-GB',{timeZone:zone,year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).formatToParts(new Date(value));
 const get=(type:string)=>parts.find(p=>p.type===type)?.value||'';
 return {date:get('year')+'-'+get('month')+'-'+get('day'),time:get('hour')+':'+get('minute')};
}
