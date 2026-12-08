import unittest
import json
from io import BytesIO
from unittest.mock import patch
import netmon_mcp as m
class TestBridge(unittest.TestCase):
    def test_initialize(self):
        r=m.response({"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}})
        self.assertEqual(r["result"]["protocolVersion"],"2025-03-26")
        self.assertEqual(r["result"]["serverInfo"]["version"],"0.4.0")
    def test_tools(self):
        r=m.response({"jsonrpc":"2.0","id":2,"method":"tools/list"})
        self.assertEqual(len(r["result"]["tools"]),8)
        self.assertTrue(all(t["annotations"]["readOnlyHint"] for t in r["result"]["tools"]))
    def test_dns_statistics(self):
        with patch.object(m,"get",return_value={"Device":"dns"}) as g:
            self.assertEqual(m.call("dns_statistics",{"device":"dns"})["Device"],"dns")
            g.assert_called_once_with(m.BASE,"/api/v1/dns",{"device":"dns"})
        with self.assertRaises(ValueError): m.call("dns_statistics",{"device":"dns","url":"https://example.com"})
    def test_all_alarms_bare_query(self):
        fixture = {"alarms": {
            "a": {"name": "netmon_sensor_test", "chart": "test", "status": "CLEAR", "value": 0},
            "b": {"name": "netmon_other_test", "chart": "test2", "status": "WARNING", "value": 1},
            "c": {"name": "unrelated", "status": "CLEAR"}
        }}
        with patch.object(m.OPENER, "open", return_value=BytesIO(json.dumps(fixture).encode())) as op:
            result = m.call("list_alarms", {})
            self.assertEqual(op.call_args.args[0].full_url, m.NETDATA + "/api/v1/alarms?all")
            self.assertEqual([a["status"] for a in result], ["CLEAR", "WARNING"])
            self.assertEqual(len(result), 2)
    def test_operational_context(self):
        from datetime import datetime, timezone
        now = datetime(2025, 1, 1, tzinfo=timezone.utc)
        def state(stamp, healthy=True):
            return {"Healthy": healthy, "Observation": {"CollectedAt": stamp, "Metrics": [
                {"Name":"suricata_up","Kind":"gauge","Integer":1,"Unit":"state"},
                {"Name":"private_detail","Kind":"gauge","Integer":42},
                {"Name":"suricata_alerts_rate","Kind":"gauge","Number":0.5}
            ]}}
        data = {"sensor":{"Adapter":"suricata","Groups":{
            "sensor":state("2025-01-01T00:00:00Z"),
            "dns":state("2024-12-31T23:00:00Z"),
            "status":state("2025-01-01T00:00:00Z", False)
        }}}
        result = m.operational_context(data, None, now)
        self.assertIsNone(result["active_alarms"])
        groups = {g["group"]:g for g in result["groups"]}
        self.assertTrue(groups["sensor"]["fresh"])
        self.assertEqual(len(groups["sensor"]["metrics"]), 2)
        self.assertFalse(groups["dns"]["fresh"])
        self.assertEqual(groups["dns"]["metrics"], [])
        self.assertFalse(groups["status"]["fresh"])
        self.assertEqual(m.operational_context(data, [], now, "missing")["groups"], [])
    def test_context_dispatch(self):
        with patch.object(m, "context_bundle", return_value={"groups":[]}) as bundle:
            self.assertEqual(m.call("operational_context", {"device":"sensor"}), {"groups":[]})
            bundle.assert_called_once_with("sensor")
    def test_context_history(self):
        import time
        now = int(time.time())
        chart = {"context":"prometheus.netmon.test","units":"state"}
        data = {"labels":["time","value"],"data":[[now-10,None],[now-20,0]]}
        with patch.object(m,"charts",return_value={"a":chart,"b":chart}), patch.object(m,"get",side_effect=[data,OSError("offline")]) as g:
            result = m.historical_context(["a","b"],60,10)
            self.assertFalse(result["complete"])
            self.assertEqual(result["charts"][0]["data"],[[now-20,0],[now-10,None]])
            self.assertEqual(result["charts"][0]["populated_rows"],1)
            self.assertEqual(result["charts"][1]["status"],"unavailable")
            self.assertEqual(g.call_args_list[0].args[2]["after"],g.call_args_list[1].args[2]["after"])
            self.assertEqual(g.call_args_list[0].args[2]["before"],g.call_args_list[1].args[2]["before"])
            self.assertEqual(g.call_args_list[0].args[2]["options"], "unaligned")
            self.assertEqual(g.call_args_list[1].args[2]["options"], "unaligned")
        with patch.object(m,"charts",return_value={}):
            with self.assertRaises(ValueError): m.historical_context(["unknown"])
        for args in ({"charts":[]},{"charts":["a","a"]},{"charts":["a"]*5},{"charts":[1]},{"charts":["a"],"points":121},{"seconds":60}):
            with self.assertRaises(ValueError): m.call("operational_context",args)
    def test_context_history_unaligned_window_boundaries(self):
        chart = {"context":"prometheus.netmon.test","units":"bytes/s"}
        def netdata_response(base, path, params, timeout=12):
            # Netdata /api/v1/data treats after as exclusive and before
            # as inclusive when options=unaligned is used.
            self.assertEqual(params["options"], "unaligned")
            return {"labels":["time","value"], "data":[
                [params["before"], 10],
                [params["after"] + 30, 20]
            ]}
        with patch.object(m, "charts", return_value={"test":chart}):
            with patch.object(m, "get", side_effect=netdata_response):
                result = m.historical_context(["test"], 900, 30)
        history = result["charts"][0]
        self.assertTrue(result["complete"])
        self.assertEqual(history["status"], "ok")
        self.assertEqual(history["data"][0][0], result["after"] + 30)
        self.assertEqual(history["data"][-1][0], result["before"])
        self.assertTrue(all(result["after"] <= row[0] <= result["before"]
                            for row in history["data"]))

    def test_context_history_dispatch(self):
        with patch.object(m,"context_bundle",return_value={"groups":[]}), patch.object(m,"historical_context",return_value={"complete":True}) as h:
            self.assertTrue(m.call("operational_context",{"charts":["a"],"seconds":60,"points":10})["history"]["complete"])
            h.assert_called_once_with(["a"],60,10)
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
