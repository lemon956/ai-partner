import { spawn, spawnSync } from 'node:child_process';
import { existsSync, mkdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const root = fileURLToPath(new URL('../', import.meta.url));
const windows = process.platform === 'win32';
const binary = path.join(root, '.bin', windows ? 'partner.exe' : 'partner');
if (!existsSync(path.join(root, 'frontend', 'node_modules')) || !existsSync(path.join(root, 'admin', 'node_modules'))) {
  console.error('请先运行 npm --prefix frontend install 和 npm --prefix admin install。');
  process.exit(1);
}
mkdirSync(path.dirname(binary), { recursive: true });
const built = spawnSync('go', ['build', '-buildvcs=false', '-o', binary, './backend/cmd/partner'], {
  cwd: root, stdio: 'inherit', env: { ...process.env, CGO_ENABLED: '0' },
});
if (built.error || built.status !== 0) {
  console.error('Go 后端构建未完成，请检查 Go 安装和依赖。');
  process.exit(1);
}

const children = [];
let stopping = false;
// 管理开发进程的退出和清理，关停时同步结束由本脚本拉起的各项服务。
function stop(code = 0) {
  if (stopping) return;
  stopping = true;
  process.exitCode = code;
  for (const child of children) {
    if (!child.pid || child.exitCode !== null) continue;
    if (windows) spawnSync('taskkill', ['/pid', String(child.pid), '/t', '/f'], { stdio: 'ignore' });
    else { try { process.kill(-child.pid, 'SIGTERM'); } catch {} }
  }
  const timer = setTimeout(() => {
    for (const child of children) {
      if (!child.pid || child.exitCode !== null) continue;
      try { windows ? child.kill('SIGKILL') : process.kill(-child.pid, 'SIGKILL'); } catch {}
    }
  }, 12000);
  timer.unref();
}
// 从统一入口拉起开发服务，跟踪子进程以便错误退出时清理其他进程。
function start(command, args, cwd) {
  const child = spawn(command, args, { cwd, stdio: 'inherit', detached: !windows });
  children.push(child);
  child.on('error', () => { console.error('开发服务未能启动，请检查依赖与端口。'); stop(1); });
  child.on('exit', (code) => { if (!stopping) stop(code ?? 1); });
}
process.on('SIGINT', () => stop());
process.on('SIGTERM', () => stop());
start(binary, [], root);
start(windows ? 'cmd.exe' : 'npm', windows ? ['/c', 'npm', 'run', 'dev'] : ['run', 'dev'], path.join(root, 'frontend'));

start(windows ? 'cmd.exe' : 'npm', windows ? ['/c', 'npm', 'run', 'dev'] : ['run', 'dev'], path.join(root, 'admin'));
