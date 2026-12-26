// 后台脚本接收推送后交给系统显示通知，延长事件生命周期直到异步展示结束。
self.addEventListener('push', event => {
  let value = {}; try { value = event.data ? event.data.json() : {}; } catch {}
  event.waitUntil(self.registration.showNotification(typeof value.title === 'string' ? value.title : '栖伴提醒', {
    body: typeof value.body === 'string' ? value.body : '', tag: String(value.id || ''), data: { url: typeof value.conversation_id==='string'&&/^[a-f0-9]{32}$/.test(value.conversation_id)?'/?conversation='+value.conversation_id:'/agenda' },
  }));
});
// 用户点击通知后优先定位可用的应用窗口，跳转目标需限制在允许的站点范围内。
self.addEventListener('notificationclick', event => {
  event.notification.close();
  event.waitUntil((async () => {
    const target=typeof event.notification.data?.url==='string'&&/^\/\?conversation=[a-f0-9]{32}$/.test(event.notification.data.url)?event.notification.data.url:'/agenda';
    const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    for (const client of windows) {
      const url = new URL(client.url);
      if (url.origin === self.location.origin && !url.pathname.startsWith('/admin/')) {
        await client.navigate(target); return client.focus();
      }
    }
    return self.clients.openWindow(target);
  })());
});
