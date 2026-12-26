// Only trusted HTTPS and browser-secure HTTP loopback origins may capture audio.
// A LAN address stays blocked even if the browser marks it secure via a flag.
// 将环境限制和功能开放策略转换为可展示的原因，供进入录音或通话前检查。
export function browserRecordingBlockReason(protocol: string, secureContext: boolean, hostname = ''): string {
 const loopback = ['localhost', '127.0.0.1', '[::1]', '::1'].includes(hostname.toLowerCase());
 if (secureContext && (protocol === 'https:' || (protocol === 'http:' && loopback))) return '';
 if (protocol === 'http:') return '当前 HTTP 地址已禁用麦克风录音。服务器本机可使用 localhost 或 127.0.0.1；局域网访问请使用受信任的 HTTPS，或上传已有录音。';
 return '当前页面不满足录音条件，请使用受信任的 HTTPS，或本机安全上下文中的 localhost / 127.0.0.1。';
}

export function currentBrowserRecordingBlockReason(): string {
 return browserRecordingBlockReason(window.location.protocol, window.isSecureContext, window.location.hostname);
}
