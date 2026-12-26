export type NoticeSummary={id:string;created_at:string;read:boolean};
// Reopening the app may announce its newest unread notice once, never a backlog
// every five seconds. Keeping a watermark also handles old rows reentering a page.
// 记录上次见过的通知与时间边界，轮询列表重排或刷新时避免重复弹出同一条未读通知。
export class ForegroundNoticeCursor {
 private seen=new Set<string>();private latest='';private initialized=false;
 next<T extends NoticeSummary>(items:T[]):T|undefined {
  const ordered=[...items].sort((a,b)=>b.created_at.localeCompare(a.created_at));
  const next=ordered.find(v=>!v.read&&!this.seen.has(v.id)&&(!this.initialized||v.created_at>=this.latest));
  for(const v of ordered)if(v.created_at>this.latest)this.latest=v.created_at;
  this.seen=new Set(ordered.map(v=>v.id));this.initialized=true;
  return next;
 }
}
