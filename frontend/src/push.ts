import { api } from './api';

// 浏览器授权、注册后台脚本和向服务端登记订阅分别执行，只有完成登记后服务端才能定向投递。
export async function enablePush() {
  if (!window.isSecureContext || !('serviceWorker' in navigator) || !('PushManager' in window) || !('Notification' in window)) throw new Error('桌面通知需要支持 Web Push 的浏览器以及 HTTPS 或 localhost。');
  // Ask only after an explicit button click; keep permission inside the gesture.
  if (await Notification.requestPermission() !== 'granted') throw new Error('尚未授予此浏览器的通知权限。');
  const { public_key } = await api<{ public_key: string }>('/push/config');
  if (!public_key) throw new Error('请先在管理后台的搜索与工具中配置 Web Push 密钥。');
  const key = Uint8Array.from(atob(public_key.replace(/-/g, '+').replace(/_/g, '/').padEnd(Math.ceil(public_key.length / 4) * 4, '=')), c => c.charCodeAt(0));
  const registration = await navigator.serviceWorker.register('/desktop-push-sw.js', { scope: '/' });
  if (!registration.active) await new Promise<void>((resolve, reject) => {
    const timeout = setTimeout(() => { clearInterval(poll); reject(new Error('通知服务启动超时，请重试。')); }, 15000);
    const poll = setInterval(() => { if (registration.active) { clearInterval(poll); clearTimeout(timeout); resolve(); } }, 100);
  });
  let subscription = await registration.pushManager.getSubscription();
  if (subscription) {
    const previous = subscription.options.applicationServerKey;
    const bytes = previous ? new Uint8Array(previous) : null;
    if (!bytes || bytes.length !== key.length || bytes.some((value, index) => value !== key[index])) throw new Error('通知密钥已更换，请先停用通知再重新启用。');
  }
  subscription ||= await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
  await api('/push/subscriptions', 'POST', subscription.toJSON());
}

// 关闭推送时同步撤销服务端登记和当前浏览器上的订阅关系。
export async function disablePush() {
  if (!('serviceWorker' in navigator)) return;
  const registrations = await navigator.serviceWorker.getRegistrations();
  const registration = registrations.find(r => r.scope === location.origin + '/' && r.active?.scriptURL === location.origin + '/desktop-push-sw.js');
  const subscription = await registration?.pushManager.getSubscription();
  if (!subscription) return;
  await api('/push/subscriptions', 'DELETE', { endpoint: subscription.endpoint });
  await subscription.unsubscribe();
}
