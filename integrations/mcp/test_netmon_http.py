import http.client
import json
import threading
import unittest
from netmon_http import make_server

class HTTPTests(unittest.TestCase):
    def setUp(self):
        self.token = "a" * 40
        self.server = make_server("127.0.0.1", 0, self.token)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join()

    def request(self, method="POST", payload=None, extra=None):
        headers = {"Authorization":"Bearer "+self.token, "Content-Type":"application/json",
                   "Accept":"application/json, text/event-stream"}
        headers.update(extra or {})
        conn = http.client.HTTPConnection("127.0.0.1", self.server.server_port, timeout=3)
        try:
            conn.request(method, "/mcp", json.dumps(payload) if payload is not None else None, headers)
            res = conn.getresponse()
            raw = res.read()
            return res.status, json.loads(raw) if raw else None
        finally:
            conn.close()

    def test_initialize_and_tools(self):
        status, body = self.request(payload={"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}})
        self.assertEqual(status, 200)
        self.assertEqual(body["result"]["protocolVersion"], "2025-11-25")
        status, body = self.request(payload={"jsonrpc":"2.0","id":2,"method":"tools/list"})
        self.assertEqual(status, 200)
        self.assertEqual(len(body["result"]["tools"]), 8)
        self.assertIn("operational_context", {t["name"] for t in body["result"]["tools"]})

    def test_notification(self):
        self.assertEqual(self.request(payload={"jsonrpc":"2.0","method":"notifications/initialized"}), (202,None))

    def test_security(self):
        self.assertEqual(self.request(extra={"Authorization":"Bearer wrong"})[0], 401)
        self.assertEqual(self.request(extra={"Origin":"https://untrusted.example"})[0], 403)
        self.assertEqual(self.request("GET")[0], 405)
        self.assertEqual(self.request("DELETE")[0], 405)
        self.assertEqual(self.request(payload={"jsonrpc":"2.0","id":1,"method":"ping"},extra={"MCP-Protocol-Version":"invalid"})[0], 400)
