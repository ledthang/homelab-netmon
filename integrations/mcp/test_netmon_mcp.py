import unittest
from unittest.mock import patch
import netmon_mcp as m
class TestBridge(unittest.TestCase):
    def test_initialize(self):
        r=m.response({"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}})
        self.assertEqual(r["result"]["protocolVersion"],"2025-03-26")
    def test_tools(self):
        r=m.response({"jsonrpc":"2.0","id":2,"method":"tools/list"})
        self.assertEqual(len(r["result"]["tools"]),6)
        self.assertTrue(all(t["annotations"]["readOnlyHint"] for t in r["result"]["tools"]))
    def test_history_allowlist(self):
        with patch.object(m,"charts",return_value={}):
            with self.assertRaises(ValueError): m.call("chart_history",{"chart":"system.cpu"})
    def test_invalid_args(self):
        for a in [{"chart":"x","seconds":86401},{"chart":"x","points":True},{"chart":"x","url":"http://example.com"}]:
            with self.assertRaises(ValueError): m.validate("chart_history",a)
    def test_notification(self):
        self.assertIsNone(m.response({"jsonrpc":"2.0","method":"notifications/initialized"}))
    def test_history(self):
        with patch.object(m,"charts",return_value={"ok":{}}),patch.object(m,"get",return_value={"data":[[1,2]]}) as g:
            self.assertEqual(m.call("chart_history",{"chart":"ok"})["data"],[[1,2]])
            self.assertEqual(g.call_args.args[2]["after"],-300)
if __name__=="__main__": unittest.main()
