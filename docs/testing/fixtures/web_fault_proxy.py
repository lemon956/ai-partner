#!/usr/bin/env python3
"""Loopback-only fault gateway for the dedicated Web test stack, never production."""
import http.client
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import mimetypes
from pathlib import Path
import socket
import threading
import time
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[3]
RUN = Path('/tmp/partner-round1-20261203-exceptions')
OUT = ROOT / 'docs/testing/evidence/web-exceptions-20261203'
LOCK = threading.Lock()


def record(value):
    with LOCK, (OUT / 'proxy-events.jsonl').open('a') as stream:
        stream.write(json.dumps(value, ensure_ascii=False) + '\n')


class Handler(BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'

    def log_message(self, *args):
        pass

    def forward(self):
        assert self.path.startswith('/') and not self.path.startswith('//')
        path = unquote(urlsplit(self.path).path)
        if self.command == 'GET' and not path.startswith('/api/') and (RUN / 'use-local-web').exists():
            mobile = path == '/client' or path.startswith('/client/')
            root = ROOT / ('client/unpackage/dist/build/web' if mobile else 'frontend/dist')
            relative = path[len('/client/'): ] if mobile and path.startswith('/client/') else '' if mobile else path.lstrip('/')
            target = (root / relative).resolve()
            if not target.is_relative_to(root.resolve()):
                self.send_error(403)
                return
            if not target.is_file():
                target = root / 'index.html'
            data = target.read_bytes()
            self.send_response(200)
            self.send_header('Content-Type', mimetypes.guess_type(target)[0] or 'application/octet-stream')
            self.send_header('Content-Length', str(len(data)))
            self.send_header('Cache-Control', 'no-store')
            self.end_headers()
            self.wfile.write(data)
            self.close_connection = True
            return
        body = self.rfile.read(int(self.headers.get('Content-Length', '0')))
        # Markers affect only this test request. Authentication and origin checks
        # remain active: preserve the browser's Host and Origin on the upstream.
        cut = b'R2-CUT' in body
        bytewise = b'R2-UTF8' in body
        connection = http.client.HTTPConnection('127.0.0.1', 18080, timeout=65)
        headers = {k: v for k, v in self.headers.items() if k.lower() not in ['connection', 'transfer-encoding']}
        try:
            connection.request(self.command, self.path, body=body or None, headers=headers)
            response = connection.getresponse()
            stream = 'text/event-stream' in response.getheader('Content-Type', '')
            self.send_response(response.status)
            for key, value in response.getheaders():
                if key.lower() not in ['connection', 'transfer-encoding', 'content-length']:
                    self.send_header(key, value)
            if not stream:
                data = response.read()
                self.send_header('Content-Length', str(len(data)))
                self.end_headers()
                self.wfile.write(data)
                return
            self.send_header('Transfer-Encoding', 'chunked')
            self.send_header('Connection', 'close')
            self.end_headers()
            self.connection.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
            seen = b''
            written = 0
            while True:
                data = response.read1(4096)
                if not data:
                    break
                pieces = [bytes([value]) for value in data] if bytewise else [data]
                for piece in pieces:
                    self.wfile.write(('%x\r\n' % len(piece)).encode() + piece + b'\r\n')
                    self.wfile.flush()
                    written += 1
                    if bytewise:
                        time.sleep(.001)
                seen += data
                if cut and b'event: delta' in seen:
                    record({'event': 'cut_after_delta', 'path': self.path, 'body_chunks': written})
                    self.connection.shutdown(socket.SHUT_RDWR)
                    self.connection.close()
                    return
            self.wfile.write(b'0\r\n\r\n')
            self.wfile.flush()
            if bytewise:
                record({'event': 'bytewise_SSE_completed', 'path': self.path, 'one_byte_chunks': written})
        except (BrokenPipeError, ConnectionResetError):
            record({'event': 'browser_disconnected', 'path': self.path})
        finally:
            connection.close()
            self.close_connection = True

    do_GET = do_POST = do_PUT = do_PATCH = do_DELETE = forward


if __name__ == '__main__':
    OUT.mkdir(exist_ok=True)
    server = ThreadingHTTPServer(('127.0.0.1', 18889), Handler)
    server.daemon_threads = True

    def stop():
        while not (RUN / 'stop-fault-proxy').exists():
            time.sleep(.2)
        server.shutdown()

    threading.Thread(target=stop, daemon=True).start()
    print('Dedicated test gateway ready: http://127.0.0.1:18889', flush=True)
    server.serve_forever()
    server.server_close()
