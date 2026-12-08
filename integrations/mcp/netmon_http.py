#!/usr/bin/env python3
"""Authenticated stateless Streamable HTTP transport for Netmon."""
import hmac
import json
import os
import socket
from http.server import BaseHTTPRequestHandler, HTTPServer
from netmon_mcp import response, MAX_LINE

VERSIONS = {"2025-03-26", "2025-06-18", "2025-11-25"}

class Handler(BaseHTTPRequestHandler):
    def setup(self):
        super().setup()
        self.connection.settimeout(15)

    def reply(self, status, body=None, headers=None):
        raw = b"" if body is None else json.dumps(body, ensure_ascii=False, allow_nan=False).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("Cache-Control", "no-store")
        if body is not None:
            self.send_header("Content-Type", "application/json")
        for k, v in (headers or {}).items():
            self.send_header(k, v)
        self.end_headers()
        if raw:
            self.wfile.write(raw)

    def authorized(self):
        if self.path != "/mcp":
            self.reply(404)
            return False
        origins = self.server.origins
        origin = self.headers.get("Origin")
        if origin is not None and origin not in origins:
            self.reply(403)
            return False
        auth = self.headers.get("Authorization", "")
        if not hmac.compare_digest(auth.encode(), self.server.authorization):
            self.reply(401, headers={"WWW-Authenticate": "Bearer"})
            return False
        return True

    def do_GET(self):
        if self.authorized():
            self.reply(405, headers={"Allow": "POST"})

    do_DELETE = do_GET

    def do_POST(self):
        if not self.authorized():
            return
        if self.headers.get("Transfer-Encoding") or self.headers.get_content_type() != "application/json":
            self.reply(415)
            return
        accept = self.headers.get("Accept", "")
        types = {x.split(";")[0].strip() for x in accept.split(",")}
        if not ({"application/json", "text/event-stream"} <= types or "*/*" in types):
            self.reply(406)
            return
        try:
            lengths = self.headers.get_all("Content-Length", [])
            if len(lengths) != 1 or not lengths[0].isdigit():
                raise ValueError()
            length = int(lengths[0])
            if not 0 < length <= MAX_LINE:
                self.reply(413)
                return
            raw = self.rfile.read(length)
            if len(raw) != length:
                raise ValueError()
            req = json.loads(raw)
        except (ValueError, OSError):
            self.reply(400, {"jsonrpc":"2.0","id":None,"error":{"code":-32700,"message":"Invalid JSON or body"}})
            return
        if not isinstance(req, dict) or req.get("jsonrpc") != "2.0" or not isinstance(req.get("method"), str):
            self.reply(400, {"jsonrpc":"2.0","id":None,"error":{"code":-32600,"message":"Invalid request"}})
            return
        version = self.headers.get("MCP-Protocol-Version", "2025-03-26")
        if version not in VERSIONS:
            self.reply(400, {"jsonrpc":"2.0","id":req.get("id"),"error":{"code":-32600,"message":"Unsupported protocol version"}})
            return
        if req["method"] == "initialize":
            params = req.get("params")
            if isinstance(params, dict) and params.get("protocolVersion") not in VERSIONS:
                req = dict(req, params=dict(params, protocolVersion="2025-11-25"))
        try:
            result = response(req)
            self.reply(202 if result is None else 200, result)
        except (ValueError, TypeError):
            self.reply(400, {"jsonrpc":"2.0","id":req.get("id"),"error":{"code":-32602,"message":"Invalid params"}})

def make_server(host, port, token, origins=()):
    if not token or len(token) < 32 or not token.isascii() or any(c.isspace() for c in token):
        raise ValueError("NETMON_MCP_TOKEN must contain at least 32 non-whitespace ASCII characters")
    server = HTTPServer((host, port), Handler)
    server.authorization = ("Bearer " + token).encode()
    server.origins = set(origins)
    return server

def main():
    with make_server(os.environ.get("NETMON_MCP_HOST", "127.0.0.1"),
                     int(os.environ.get("NETMON_MCP_PORT", "9878")),
                     os.environ.get("NETMON_MCP_TOKEN", ""),
                     os.environ.get("NETMON_MCP_ORIGINS", "").split()) as server:
        server.serve_forever()

if __name__ == "__main__":
    main()
