# Suricata monitoring

Netmon consumes the Prometheus text endpoint of [Corelight Suricata Exporter](https://github.com/corelight/suricata_exporter) (v0.6.2 target). Install the exporter independently according to upstream documentation. No raw command socket, EVE log ingestion or incident analysis is implemented.

## Configuration

Install the upstream exporter as a separate service. Use the full metrics URL, normally `/metrics`, and ensure the Netmon service trusts the HTTPS certificate. Merge a device entry into the existing configuration:

```json
{"ID":"sensor","Adapter":"suricata","Endpoint":"https://sensor.example.net/metrics","CaptureMode":"af_packet"}
```

Endpoint is the full metrics URL. HTTP is permitted on a restricted trusted network; prefer HTTPS with a trusted certificate. Do not expose the exporter or the Suricata command socket publicly. Grant exporter access to the socket with least privilege and review its service sandbox. Never grant membership in the root group merely to collect metrics. Netmon sends GET only, refuses redirects and limits requests to 10 seconds and 2 MiB.

## Collection and rate semantics

The sensor group polls every 15 seconds. Failed collection resets rate baselines; first samples have no rates. Source uptime and observation interval guard restart and stale samples. Family membership changes or counter decreases suppress affected rates. Float counters above 2^53 are not used. Capture worker membership changes suppress all rates. A restart that cannot be inferred from sampled counters and uptime may escape detection. Rates use source uptime deltas; collection clocks and statistics refresh can differ.

The adapter maps capture/decoder, detection, flow creation, protocol flow, TCP gaps/memcap, emergency events, global memory and per-engine rules. Capture/decoder worker charts are separate from aggregates; do not sum both. Global and worker modes must not be mixed within a family. Active flow gauges are intentionally excluded because worker-only values omit recycler contributions. Application transactions, parser errors and active TCP sessions are not mapped. Rules are per engine, not summed across threads. Detection alerts are not unique incidents.

Set CaptureMode to af_packet only when confirmed; otherwise omit it to suppress drop ratios. AF_PACKET drop ratio is delta kernel drops divided by delta kernel packets (including drops), not drops divided by packets plus drops. Zero traffic has no ratio. Aggregate ratios use weighted deltas. Other capture modes are not supported for ratios.

## Upgrade and verification

Merge the updated Netdata job selector and profile; review optional capture-loss, rules-failed and alert-overflow alarm templates before enabling them. Existing device readiness alarms cover collection failure. Existing MCP snapshot, network health and chart history tools support the sensor without a new tool. Selected unlabeled gauges may be stored in optional SQLite history. Automated tests cover parsing, rate guards and HTTP collection; end-to-end chart and alarm acceptance is pending.

```sh
curl -fsS http://127.0.0.1:9877/healthz
curl -fsS http://127.0.0.1:9877/metrics | grep '^netmon_suricata_'
```

Allow at least two distinct successful samples before checking derived rates. Review chart contexts and alarm registration in Netdata; do not interrupt production capture merely to test alerts.
