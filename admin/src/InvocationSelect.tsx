import {useEffect,useId,useRef,useState,type KeyboardEvent,type ReactNode} from 'react';
import {createPortal} from 'react-dom';
import {Check,ChevronDown} from 'lucide-react';
import type {InvocationChoice} from '../../shared/model-invocations.ts';

type Hint={text:string;left:number;top:number;width:number;host:HTMLElement};
function hintAt(text:string,element:HTMLElement):Hint{const r=element.getBoundingClientRect(),width=Math.min(340,window.innerWidth-24);return {text,width,host:element.closest('dialog')??document.body,left:Math.max(12,Math.min(r.left,window.innerWidth-width-12)),top:r.bottom+94<window.innerHeight?r.bottom+8:Math.max(12,r.top-88)};}
function FloatingHint({hint,id}:{hint:Hint|null;id:string}){if(!hint)return null;return createPortal(<div id={id} role="tooltip" className="invocation-tooltip" style={{left:hint.left,top:hint.top,width:hint.width}}>{hint.text}</div>,hint.host);}

export function UnavailableHint({reason,children}:{reason:string;children:ReactNode}){
 const id=useId(),[hint,setHint]=useState<Hint|null>(null);
 return <div className={`invocation-hint${reason?' unavailable':''}`} tabIndex={reason?0:undefined} aria-describedby={hint?id:undefined} onMouseEnter={e=>{if(reason)setHint(hintAt(reason,e.currentTarget));}} onMouseLeave={e=>{if(document.activeElement!==e.currentTarget)setHint(null);}} onFocus={e=>{if(reason)setHint(hintAt(reason,e.currentTarget));}} onBlur={()=>setHint(null)} onKeyDown={e=>{if(e.key==='Escape')setHint(null);}}>{children}<FloatingHint id={id} hint={hint}/></div>;
}

// aria-disabled options remain focusable so both pointer and keyboard users can
// discover why an option is unavailable. Selection is guarded in onClick too.
// 调用方式选项来自模型和用途共同支持的范围，对不可用项保留具体原因。
export default function InvocationSelect({label,value,choices,changed,disabled=false}:{label:string;value:string;choices:InvocationChoice[];changed:(choice:InvocationChoice)=>void;disabled?:boolean}){
 const id=useId(),root=useRef<HTMLDivElement>(null),trigger=useRef<HTMLButtonElement>(null),options=useRef<(HTMLButtonElement|null)[]>([]);
 const [open,setOpen]=useState(false),[active,setActive]=useState(0),[hint,setHint]=useState<Hint|null>(null);
 const selected=choices.find(c=>c.id===value);
 const close=(restore=false)=>{setOpen(false);setHint(null);if(restore)trigger.current?.focus();};
 const focus=(index:number)=>{setActive(index);options.current[index]?.scrollIntoView({block:'nearest'});options.current[index]?.focus({preventScroll:true});};
 const show=(index:number)=>{setActive(index);setOpen(true);};
 useEffect(()=>{if(!open)return;const frame=requestAnimationFrame(()=>focus(active));const outside=(e:PointerEvent)=>{if(!root.current?.contains(e.target as Node))close();};document.addEventListener('pointerdown',outside);return()=>{cancelAnimationFrame(frame);document.removeEventListener('pointerdown',outside);};},[open]);
 useEffect(()=>{close();},[value,disabled]);
 // 自定义选择器需同时支持键盘移动、确认与关闭，保持焦点与当前选项一致。
 function keys(e:KeyboardEvent){
  if(e.key==='Escape'&&open){e.preventDefault();e.stopPropagation();close(true);return;}
  if(e.key==='Tab'){close();return;}
  if(['ArrowDown','ArrowUp','Home','End'].includes(e.key)){e.preventDefault();const count=choices.length;if(!count)return;const index=e.key==='Home'?0:e.key==='End'?count-1:open?(active+(e.key==='ArrowDown'?1:-1)+count)%count:Math.max(0,choices.findIndex(c=>c.id===value));if(open)focus(index);else show(index);}
 }
 return <div ref={root} className="invocation-select" onKeyDown={keys}>
  <span id={`${id}-label`} className="invocation-select-label">{label}</span>
  <button ref={trigger} type="button" className={`invocation-select-trigger${selected?.reason?' invalid':''}`} role="combobox" aria-labelledby={`${id}-label`} aria-haspopup="listbox" aria-controls={`${id}-list`} aria-expanded={open} disabled={disabled} onClick={()=>open?close():show(Math.max(0,choices.findIndex(c=>c.id===value)))}><span>{selected?.label||(value?'原调用方式不可用，请重新选择':'请选择调用方式')}</span><ChevronDown size={16}/></button>
  {selected?.reason&&<p className="form-error">{selected.reason}</p>}
  {open&&<div id={`${id}-list`} className="invocation-select-list" role="listbox" aria-labelledby={`${id}-label`}>
   {choices.map((choice,index)=><button ref={el=>{options.current[index]=el;}} key={choice.id} type="button" className={`invocation-option${choice.reason?' unavailable':''}`} role="option" aria-selected={choice.id===value} aria-disabled={!!choice.reason} aria-describedby={hint&&choice.reason?`${id}-hint`:undefined} tabIndex={index===active?0:-1} onFocus={e=>{setActive(index);setHint(choice.reason?hintAt(choice.reason,e.currentTarget):null);}} onMouseEnter={e=>setHint(choice.reason?hintAt(choice.reason,e.currentTarget):null)} onMouseLeave={e=>{if(document.activeElement!==e.currentTarget)setHint(null);}} onClick={e=>{if(choice.reason){e.preventDefault();setHint(hintAt(choice.reason,e.currentTarget));return;}changed(choice);close(true);}}><span><strong>{choice.label}</strong><small>{choice.description}</small>{choice.reason&&<small className="invocation-unavailable-note">不可用 · 悬浮或聚焦查看原因</small>}</span>{choice.id===value&&<Check size={16}/>}</button>)}
  </div>}
  <FloatingHint id={`${id}-hint`} hint={hint}/>
 </div>;
}
