import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { X } from 'lucide-react';

// 模型相关页面共用抽屉容器，将标题、关闭行为和编辑区与背景页面的表单隔离。
export default function CatalogDialog({ title, description, busy, close, children, footer, headerAction, compact = false, dirty = false }: {
  title: string; description: string; busy: boolean; close: () => void;
  children: ReactNode; footer: ReactNode; headerAction?:ReactNode; compact?: boolean; dirty?: boolean;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleID = useId();
  const [confirmClose,setConfirmClose] = useState(false);
  const pointerStartedOutside = useRef(false);
  const requestClose = () => { if(busy)return;if(dirty)setConfirmClose(true);else close(); };
  const outside = (x:number,y:number) => {const r=ref.current!.getBoundingClientRect();return x<r.left||x>r.right||y<r.top||y>r.bottom;};
  useEffect(() => {
    const dialog = ref.current!;
    const previous = document.activeElement as HTMLElement | null;
    const overflow = document.body.style.overflow;
    dialog.showModal(); dialog.querySelector<HTMLElement>('[data-dialog-autofocus]')?.focus(); document.body.style.overflow = 'hidden';
    return () => { dialog.close(); document.body.style.overflow = overflow; previous?.focus(); };
  }, []);
  return <dialog ref={ref} className={`catalog-dialog${compact ? ' compact' : ''}`} aria-labelledby={titleID}
    onPointerDown={event=>{pointerStartedOutside.current=event.target===ref.current&&outside(event.clientX,event.clientY);}}
    onPointerCancel={()=>{pointerStartedOutside.current=false;}}
    onClick={event=>{const dismiss=pointerStartedOutside.current&&event.target===ref.current&&outside(event.clientX,event.clientY);pointerStartedOutside.current=false;if(dismiss)requestClose();}}
    onCancel={event => { event.preventDefault();event.stopPropagation();requestClose(); }}>
    <header className="catalog-dialog-header"><div><h2 id={titleID}>{title}</h2><p>{description}</p></div>{headerAction}<button type="button" className="catalog-close" aria-label="关闭" disabled={busy} onClick={requestClose}><X size={20}/></button></header>
    <div className="catalog-dialog-content">{children}</div>
    <footer className="catalog-dialog-footer">{footer}</footer>
    {confirmClose&&<CatalogDialog compact title="有未保存的修改" description="关闭后，这次未保存的内容将被放弃。" busy={busy} close={()=>setConfirmClose(false)} footer={<div className="catalog-delete-actions"><button type="button" className="button secondary" data-dialog-autofocus onClick={()=>setConfirmClose(false)}>继续编辑</button><button type="button" className="button danger" onClick={()=>{setConfirmClose(false);close();}}>放弃修改并关闭</button></div>}><p>请先保存修改，或确认放弃后关闭。</p></CatalogDialog>}
  </dialog>;
}
