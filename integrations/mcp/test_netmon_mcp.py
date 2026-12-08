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

    def test_operational_context_freshness_boundaries_and_missing_timestamp(self):
        from datetime import datetime, timedelta, timezone

        now = datetime(2025, 1, 1, tzinfo=timezone.utc)

        def group(stamp, name):
            return {
                "Healthy": True,
                "Observation": {
                    "CollectedAt": stamp,
                    "Metrics": [{"Name": "suricata_up", "Kind": "gauge", "Integer": 1}],
                },
            }

        data = {
            "sensor": {"Adapter": "suricata", "Groups": {
                "sensor": group((now - timedelta(seconds=75)).isoformat(), "sensor"),
            }},
            "sensor_old": {"Adapter": "suricata", "Groups": {
                "sensor": group((now - timedelta(seconds=75, microseconds=1)).isoformat(), "sensor"),
            }},
            "dns": {"Adapter": "adguardhome", "Groups": {
                "dns": group((now - timedelta(seconds=105)).isoformat(), "dns"),
            }},
            "dns_old": {"Adapter": "adguardhome", "Groups": {
                "dns": group((now - timedelta(seconds=105, microseconds=1)).isoformat(), "dns"),
            }},
            "missing": {"Adapter": "suricata", "Groups": {
                "sensor": group(None, "sensor"),
            }},
            "future": {"Adapter": "suricata", "Groups": {
                "sensor": group((now + timedelta(seconds=5)).isoformat(), "sensor"),
            }},
            "future_skewed": {"Adapter": "suricata", "Groups": {
                "sensor": group((now + timedelta(seconds=5, microseconds=1)).isoformat(), "sensor"),
            }},
        }

        result = m.operational_context(data, [], now)
        groups = {(g["device"], g["group"]): g for g in result["groups"]}

        self.assertTrue(groups[("sensor", "sensor")]["fresh"])
        self.assertEqual(groups[("sensor", "sensor")]["age_seconds"], 75)
        self.assertFalse(groups[("sensor_old", "sensor")]["fresh"])
        self.assertEqual(groups[("sensor_old", "sensor")]["metrics"], [])

        self.assertTrue(groups[("dns", "dns")]["fresh"])
        self.assertEqual(groups[("dns", "dns")]["age_seconds"], 105)
        self.assertFalse(groups[("dns_old", "dns")]["fresh"])
        self.assertEqual(groups[("dns_old", "dns")]["metrics"], [])

        self.assertFalse(groups[("missing", "sensor")]["fresh"])
        self.assertIsNone(groups[("missing", "sensor")]["age_seconds"])
        self.assertIsNone(groups[("missing", "sensor")]["collected_at"])
        self.assertEqual(groups[("missing", "sensor")]["metrics"], [])

        self.assertTrue(groups[("future", "sensor")]["fresh"])
        self.assertFalse(groups[("future_skewed", "sensor")]["fresh"])
        self.assertEqual(groups[("future_skewed", "sensor")]["metrics"], [])

    def test_operational_context_unknown_group_is_not_fresh(self):
        from datetime import datetime, timezone

        now = datetime(2025, 1, 1, tzinfo=timezone.utc)
        data = {"device": {"Adapter": "test", "Groups": {
            "new_unmapped_group": {
                "Healthy": True,
                "Observation": {
                    "CollectedAt": now.isoformat(),
                    "Metrics": [{"Name": "suricata_up", "Kind": "gauge", "Integer": 1}],
                },
            },
        }}}

        result = m.operational_context(data, [], now)
        group = result["groups"][0]
        self.assertFalse(group["fresh"])
        self.assertEqual(group["metrics"], [])

    def test_history_preserves_consecutive_nulls_and_timestamp_gaps(self):
        import time

        start = int(time.time()) - 300
        chart = {"context": "prometheus.netmon.test", "units": "bytes/s"}
        # Deliberately unordered. The absent start+180 timestamp represents a
        # missing bucket; consecutive null values must remain null.
        upstream = {
            "labels": ["time", "value"],
            "data": [
                [start + 240, None],
                [start, 12.5],
                [start + 120, None],
                [start + 60, None],
            ],
        }

        with patch.object(m, "charts", return_value={"test": chart}):
            with patch.object(m, "get", return_value=upstream):
                result = m.historical_context(["test"], 600, 30)

        history = result["charts"][0]
        self.assertTrue(result["complete"])
        self.assertEqual(history["status"], "ok")
        self.assertEqual(history["data"], [
            [start, 12.5],
            [start + 60, None],
            [start + 120, None],
            [start + 240, None],
        ])
        self.assertEqual(history["populated_rows"], 1)
        # No zero-fill, interpolation, or synthetic row for the missing bucket.
        self.assertNotIn([start + 60, 0], history["data"])
        self.assertNotIn([start + 180, 0], history["data"])
        self.assertNotIn([start + 180, None], history["data"])
        self.assertEqual(len(history["data"]), len(upstream["data"]))

    def test_history_missing_timestamp_marks_chart_unavailable(self):
        chart = {"context": "prometheus.netmon.test", "units": "bytes/s"}
        malformed = {"labels": ["time", "value"], "data": [[None, 10.0]]}

        with patch.object(m, "charts", return_value={"test": chart}):
            with patch.object(m, "get", return_value=malformed):
                result = m.historical_context(["test"], 600, 30)

        self.assertFalse(result["complete"])
        self.assertEqual(result["charts"][0]["status"], "unavailable")
        self.assertIsNone(result["charts"][0]["data"])

    def test_empty_history_is_successful_but_has_no_populated_rows(self):
        chart = {"context": "prometheus.netmon.test", "units": "bytes/s"}
        empty = {"labels": ["time", "value"], "data": []}

        with patch.object(m, "charts", return_value={"test": chart}):
            with patch.object(m, "get", return_value=empty):
                result = m.historical_context(["test"], 600, 30)

        self.assertTrue(result["complete"])
        self.assertEqual(result["charts"][0]["status"], "ok")
        self.assertEqual(result["charts"][0]["data"], [])
        self.assertEqual(result["charts"][0]["populated_rows"], 0)

    def test_operational_context_jsonrpc_handler_with_mocked_upstreams(self):
        import time
        from datetime import datetime, timezone

        chart_id = "netmon.suricata.capture"
        chart = {"context": "prometheus.netmon.suricata", "units": "bytes/s"}
        collected_at = datetime.now(timezone.utc).isoformat()
        snapshot = {"sensor": {"Adapter": "suricata", "Groups": {
            "sensor": {
                "Healthy": True,
                "LastSuccess": collected_at,
                "Attempts": 1,
                "Errors": 0,
                "Observation": {
                    "CollectedAt": collected_at,
                    "Metrics": [
                        {"Name": "suricata_up", "Kind": "gauge", "Integer": 1},
                    ],
                },
            },
        }}}

        def mocked_upstream(base, path, params=None, timeout=12):
            if base == m.BASE and path == "/api/v1/snapshot":
                return snapshot
            if base == m.NETDATA and path == "/api/v1/alarms?all":
                return {"alarms": {}}
            if base == m.NETDATA and path == "/api/v1/charts":
                return {"charts": {chart_id: chart}}
            if base == m.NETDATA and path == "/api/v1/data":
                self.assertEqual(params["options"], "unaligned")
                return {"labels": ["time", "value"], "data": [
                    [params["before"], None],
                    [params["after"] + 60, None],
                ]}
            self.fail(f"Unexpected upstream request: {base}{path}")

        request = {
            "jsonrpc": "2.0",
            "id": 42,
            "method": "tools/call",
            "params": {
                "name": "operational_context",
                "arguments": {"charts": [chart_id], "seconds": 600, "points": 30},
            },
        }
        with patch.object(m, "get", side_effect=mocked_upstream):
            response = m.response(request)

        self.assertEqual(response["id"], 42)
        self.assertNotIn("error", response)
        payload = json.loads(response["result"]["content"][0]["text"])
        self.assertTrue(payload["history"]["complete"])
        self.assertEqual(payload["history"]["charts"][0]["status"], "ok")
        self.assertEqual(payload["history"]["charts"][0]["populated_rows"], 0)
        self.assertTrue(all(row[1] is None for row in payload["history"]["charts"][0]["data"]))
        self.assertEqual(len(payload["history"]["charts"][0]["data"]), 2)
        self.assertTrue(payload["groups"][0]["fresh"])
        self.assertEqual(payload["active_alarms"], [])

    def test_collector_interval_freshness_policy(self):
        from datetime import datetime, timedelta, timezone
        now = datetime(2025, 1, 1, tzinfo=timezone.utc)
        groups = {}
        intervals = {"poe": 30, "temperature": 120, "config": 300,
                     "radios": 60, "details": 60, "memory": 120,
                     "poe_ports": 120, "poe_port_power": 120,
                     "ip_pools": 120, "dhcp": 60}
        for group, interval in intervals.items():
            groups[group] = {"Healthy": True, "Observation": {
                "CollectedAt": (now-timedelta(seconds=2*interval+45)).isoformat(),
                "Metrics": [{"Name":"temperature_state","Kind":"gauge","Integer":2}]}}
        groups["unknown"] = groups["poe"]
        data = {"fixture":{"Adapter":"test","Groups":groups,
                           "GroupIntervalsSeconds":intervals}}
        out = {g["group"]:g for g in m.operational_context(data, [], now)["groups"]}
        for group, interval in intervals.items():
            self.assertTrue(out[group]["fresh"], group)
            self.assertEqual(out[group]["freshness_limit_seconds"], 2*interval+45)
            self.assertEqual(out[group]["collection_interval_seconds"], interval)
            self.assertEqual(out[group]["freshness_policy"], "collector_interval")
            self.assertEqual(out[group]["metrics"][0]["value"], 2)
        self.assertEqual(out["unknown"]["freshness_reason"], "unmapped")
        later = now + timedelta(microseconds=1)
        out = {g["group"]:g for g in m.operational_context(data, [], later)["groups"]}
        self.assertTrue(all(not out[g]["fresh"] and out[g]["freshness_reason"] == "stale" for g in intervals))
        data["fixture"]["GroupIntervalsSeconds"] = {"poe": True}
        out = {g["group"]:g for g in m.operational_context(data, [], now)["groups"]}
        self.assertEqual(out["poe"]["freshness_reason"], "unmapped")

    def test_history_row_metadata(self):
        import time
        now = int(time.time())
        chart = {"context":"prometheus.netmon.test","units":"state"}
        rows = [[now-10,None,None],[now-20,0,None],[now-30,1,2]]
        with patch.object(m,"charts",return_value={"a":chart,"b":chart}), patch.object(m,"get",side_effect=[{"labels":["time","a","b"],"data":rows},TimeoutError()]):
            result = m.historical_context(["a","b"],60,10)
        self.assertFalse(result["retrieval_complete"])
        self.assertEqual(result["complete"], result["retrieval_complete"])
        a,b = result["charts"]
        self.assertEqual((a["row_count"],a["populated_rows"],a["null_rows"],a["partial_rows"]),(3,2,1,1))
        self.assertAlmostEqual(a["populated_row_ratio"],2/3)
        self.assertEqual(a["data"],list(reversed(rows)))
        self.assertEqual(b["error_reason"],"timeout")
        self.assertIsNone(b["row_count"])
        self.assertIsNone(b["populated_row_ratio"])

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
