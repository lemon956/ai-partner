#!/usr/bin/env python3
"""P0 browser acceptance fixture. No external API calls; bind loopback only.

Last user message containing P0-401 / P0-429 / P0-TIMEOUT / P0-BROKEN /
P0-SLOW selects a deterministic response. All other requests succeed.
"""
import json
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))))
        users = [m for m in body.get("messages", []) if m.get("role") == "user"]
        text = str(users[-1].get("content", "")) if users else ""
        if "P0-401" in text or "P0-429" in text:
            code = 401 if "P0-401" in text else 429
            self.send_response(code)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"error": {"message": "P0 simulated upstream error", "type": "test", "code": code}}).encode())
            return
        if "P0-TIMEOUT" in text:
            time.sleep(50)  # Exceeds the real provider's 45 s header timeout.
        try:
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.end_headers()
            tokens = ["P0模拟回复：", "仅用于验收。"]
            if "P0-SLOW" in text:
                tokens = ["P0慢流开始。"] + [f"片段{i}。" for i in range(1, 61)]
            for token in tokens:
                event = {"choices": [{"index": 0, "delta": {"content": token}}]}
                self.wfile.write(("data: " + json.dumps(event, ensure_ascii=False) + "\n\n").encode())
                self.wfile.flush()
                if "P0-BROKEN" in text:
                    return  # EOF without finish_reason or [DONE].
                time.sleep(1 if "P0-SLOW" in text else 0.05)
            self.wfile.write(b'data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}\n\ndata: [DONE]\n\n')
            self.wfile.flush()
        except (BrokenPipeError, ConnectionResetError):
            pass


if __name__ == "__main__":
    ThreadingHTTPServer(("127.0.0.1", 18090), Handler).serve_forever()
