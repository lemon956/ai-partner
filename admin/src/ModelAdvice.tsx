import { CircleHelp } from 'lucide-react';
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { modelRoleDefinitions } from '../../shared/model-framework.ts';
import { modelAdvice, type AdviceRole } from './model-advice';
import './model-advice.css';

// 弹层放在表单外，避免被路由列表、抽屉或可滚动容器裁切。
export default function ModelAdvice({ role }: { role: AdviceRole }) {
  const button = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const id = useId();
  const [visible, setVisible] = useState(false);
  const [pinned, setPinned] = useState(false);
  const title = role === 'classifier' ? '语义决策模型' : modelRoleDefinitions[role].name;
  const { focus, detail } = modelAdvice[role];
  const open = visible || pinned;

  useLayoutEffect(() => {
    if (!open) return;
    function place() {
      if (!button.current || !panel.current) return;
      const anchor = button.current.getBoundingClientRect();
      const { width, height } = panel.current.getBoundingClientRect();
      const gap = 8;
      const top = anchor.bottom + gap + height <= window.innerHeight - 12
        ? anchor.bottom + gap : anchor.top - height - gap;
      panel.current.style.left = Math.max(12, Math.min(anchor.left - 12, window.innerWidth - width - 12)) + 'px';
      panel.current.style.top = Math.max(12, top) + 'px';
    }
    place();
    window.addEventListener('resize', place);
    window.addEventListener('scroll', place, true);
    return () => {
      window.removeEventListener('resize', place);
      window.removeEventListener('scroll', place, true);
    };
  }, [open, role]);

  useEffect(() => {
    if (!open) return;
    function close() { setVisible(false); setPinned(false); }
    function outside(event: PointerEvent) {
      if (!button.current?.contains(event.target as Node) && !panel.current?.contains(event.target as Node)) close();
    }
    // 从已固定的建议移到另一个用途时，始终只保留当前一份说明。
    function switchRole(event: PointerEvent) {
      const next = event.target instanceof Element && event.target.closest('.model-advice-button');
      if (next && next !== button.current) close();
    }
    function escape(event: KeyboardEvent) { if (event.key === 'Escape') close(); }
    document.addEventListener('pointerdown', outside);
    document.addEventListener('pointerover', switchRole);
    document.addEventListener('keydown', escape);
    return () => {
      document.removeEventListener('pointerdown', outside);
      document.removeEventListener('pointerover', switchRole);
      document.removeEventListener('keydown', escape);
    };
  }, [open]);

  return <>
    <button ref={button} type="button" className="model-advice-button"
      aria-label={title + '的模型选择建议'} aria-describedby={open ? id : undefined}
      onMouseEnter={() => setVisible(true)} onMouseLeave={() => setVisible(false)}
      onFocus={() => setVisible(true)} onBlur={() => { setVisible(false); setPinned(false); }}
      onClick={(event) => {
        // 位于 summary 中时避免切换编辑区，触屏点击可以固定或关闭建议。
        event.preventDefault();
        event.stopPropagation();
        setVisible(false);
        setPinned(!pinned);
      }}>
      <CircleHelp size={16} strokeWidth={1.8} aria-hidden />
    </button>
    {open && createPortal(
      <div ref={panel} id={id} role="tooltip" className="model-advice-tip">
        <span>{title} · 选型建议</span>
        <strong>{focus}</strong>
        <div>{detail}</div>
      </div>, button.current?.closest('dialog') ?? document.body)}
  </>;
}
