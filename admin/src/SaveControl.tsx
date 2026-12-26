import { createContext, useContext, useId } from 'react';
import { createPortal } from 'react-dom';
import { LoaderCircle, Save } from 'lucide-react';

export const SaveSlot = createContext<HTMLElement | null>(null);

type Props = {
  name: string;
  dirty: boolean;
  busy: boolean;
  reason: string;
  error: string;
  hint: string;
  inDialog?: boolean;
  save?: () => void;
};

// 普通页面把保存操作挂到固定的公共位置。模态框打开后外层不可交互，因此在弹窗内提供操作入口。
// A modal dialog makes the page header inert. Keep its own action in the
// non-scrolling footer, and mount only the active page's action in the header.
export default function SaveControl({name, dirty, busy, reason, error, hint, inDialog, save}: Props) {
  const slot = useContext(SaveSlot);
  const statusID = useId();
  const issue = busy ? '' : (dirty && reason) || error;
  const status = issue || (busy ? '正在保存…' : dirty ? '待保存' : '已同步');
  const control = <div className="save-control" data-state={issue ? 'issue' : dirty ? 'dirty' : 'clean'}>
    <span id={statusID} role="status" title={issue || hint}>{status}</span>
    <button type={save ? 'button' : 'submit'} form={save ? undefined : 'admin-settings'}
      className="button primary" aria-describedby={statusID} disabled={busy || !!reason}
      title={reason || hint} onClick={save}>
      {busy ? <LoaderCircle size={16} className="spin"/> : <Save size={16}/>}
      保存{name}
    </button>
  </div>;
  return slot && !inDialog ? createPortal(control, slot) : control;
}
