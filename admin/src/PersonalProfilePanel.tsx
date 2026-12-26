import { useEffect, useRef, useState } from 'react';
import { Camera, UserRound } from 'lucide-react';
import { api } from './api';

type Profile = { user_name: string; user_avatar: string };

// Select and crop locally. Only the confirmed thumbnail is sent to the server.
// 在浏览器内把用户选择的图片处理为头像缩略图，先预览再提交，减少上传数据量。
async function thumbnail(file: File): Promise<string> {
  if (!['image/jpeg','image/png','image/webp'].includes(file.type) || file.size > 24 * 1024 * 1024)
    throw new Error('请选择 24 MiB 以内的 JPG、PNG 或 WebP 图片。');
  const bitmap = await createImageBitmap(file);
  try {
    const side = Math.min(bitmap.width, bitmap.height);
    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = Math.min(256, side);
    const context = canvas.getContext('2d');
    if (!context || !side) throw new Error('未能读取这张图片。');
    context.fillStyle = '#fff';
    context.fillRect(0, 0, canvas.width, canvas.height);
    context.drawImage(bitmap, (bitmap.width-side)/2, (bitmap.height-side)/2, side, side, 0, 0, canvas.width, canvas.height);
    return canvas.toDataURL('image/jpeg', .92).split(',')[1];
  } finally { bitmap.close(); }
}

export default function PersonalProfilePanel({ name, changed }: { name: string; changed: (name: string) => void }) {
  const input = useRef<HTMLInputElement>(null);
  const [avatar, setAvatar] = useState('');
  const [preview, setPreview] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const serial = useRef(0);
  useEffect(() => {
    if (busy || preview) return;
    const refresh = async () => {
      if (document.hidden) return;
      const id = ++serial.current;
      try {
        const profile = await api<Profile>('/me/profile');
        if (id === serial.current) { setAvatar(profile.user_avatar); setError(''); }
      } catch (e) { if (id === serial.current) setError((e as Error).message); }
    };
    void refresh();
    const timer = window.setInterval(refresh, 10000);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      serial.current++;
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [busy, preview]);

  // 更换文件时处理当前选择的图片并更新预览，取消选择不应覆盖已保存的头像。
  async function select(file: File) {
    setBusy(true); setError(''); setNotice('');
    try { setPreview(await thumbnail(file)); }
    catch { setNotice('图片读取失败，请选择 24 MiB 以内的 JPG、PNG 或 WebP 图片。'); }
    finally { setBusy(false); }
  }
  // 头像和姓名可以分别更新，提交时只修改本次确认的资料字段。
  async function saveAvatar(value: string) {
    if (!value && !window.confirm('恢复默认头像？将移除照片，使用名称首字作为头像。')) return;
    setBusy(true); setError(''); setNotice('');
    try {
      const profile = await api<Profile>('/me/profile', 'PATCH', { user_avatar: value });
      setAvatar(profile.user_avatar); setPreview('');
      setNotice(value ? '头像已更新' : '已恢复默认头像');
    } catch (e) { setNotice((e as Error).message); }
    finally { setBusy(false); }
  }
  const photo = preview || avatar;
  const length = Array.from(name.trim()).length;
  return <>
    <div className="admin-section-heading"><UserRound size={21}/><div>
      <h2>个人资料</h2><p>头像和默认称呼与手机同步。可在「机器人管理」中为每个机器人单独设置称呼。</p>
    </div></div>
    <div className="personal-profile">
      <div className="profile-photo">
        <div className="profile-circle">{photo
          ? <img src={'data:image/jpeg;base64,'+photo} alt={preview?'新头像预览':'个人头像'}/>
          : <span>{Array.from(name.trim())[0] || '我'}</span>}</div>
        <div>
          <h3>{preview ? '新头像预览' : '个人头像'}</h3>
          <input type="file" hidden ref={input} accept="image/png,image/jpeg,image/webp" aria-label="选择头像"
            onChange={e=>{const file=e.target.files?.[0]; e.target.value=''; if (file) void select(file);}}/>
          <div className="profile-photo-actions">
            {preview ? <>
              <button type="button" disabled={busy} className="button primary" onClick={()=>void saveAvatar(preview)}>使用这张头像</button>
              <button type="button" disabled={busy} className="button secondary" onClick={()=>{setPreview('');setNotice('');}}>取消</button>
            </> : <>
              <button type="button" disabled={busy} className="button secondary" onClick={()=>input.current?.click()}><Camera size={16}/>更换头像</button>
              {avatar && <button type="button" disabled={busy} className="profile-reset" onClick={()=>void saveAvatar('')}>恢复默认头像</button>}
            </>}
          </div>
        </div>
      </div>
      {error && <p className="admin-alert error" role="alert">{error}</p>}
      {notice && <p className="hint" role="status">{notice}</p>}
      <label className="profile-name"><span>默认称呼<small>{length} / 48</small></span>
        <input value={name} autoComplete="off" placeholder="输入你的名称" aria-invalid={length>48 || (name.length>0 && !length)}
          onChange={e=>changed(e.target.value)}/>
      </label>
    </div>
  </>;
}
