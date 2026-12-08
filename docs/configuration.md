# Configuration and API

Netmon reads JSON from `-config` (default `config.json`; systemd uses `/etc/netmon/config.json`). Unknown fields are rejected. See [example](../configs/example.json).

| Field | Default / meaning |
|---|---|
| Listen | 127.0.0.1:9877 |
| Devices | 1–64 configured devices, unique nonempty IDs |
| HistoryPath | /var/lib/netmon/history.db |
| RetentionDays | 7 (1–90) |
| DisableHistory | false; set true when Netdata is the sole history store |

Each device needs ID and Adapter. SNMP adapters need Host and CommunityFile, with optional Port (default 161). The se109p adapter needs Endpoint (the snapshot URL from [SE109P Pro Exporter](https://github.com/ledthang/se109p-pro-exporter), not the switch URL). Refer to the exporter repository for installation and configuration. CiscoEnrichment, ArubaEnrichment and MikroTikEnrichment default to false; see [vendor enrichment](vendor-enrichment.md). Restart Netmon after changes.

## Read-only endpoints

| Endpoint | Behavior |
|---|---|
| GET /healthz | 200 when all required groups are healthy/fresh, otherwise 503 |
| GET /api/v1/snapshot | Per-device group states and last successful observations |
| GET /metrics | Prometheus text gauges, omitting unhealthy/stale group telemetry |
| GET /api/v1/history | Aggregated SQLite samples; 503 when disabled |

Snapshots retain older values on failure. Check Healthy and LastSuccess, not merely the presence of a metric. Optional groups do not gate readiness.

## History

The systemd StateDirectory holds the default SQLite database. Retention pruning runs periodically. The database stores selected gauges, including bandwidth, unicast/multicast/broadcast rates, CPU/storage, PoE and interface status. Not every exported metric is retained. Netdata can retain additional metrics separately.

```sh
curl -G http://127.0.0.1:9877/api/v1/history \
  --data-urlencode 'device=router' \
  --data-urlencode 'metric=interface_rx_rate' \
  --data-urlencode 'labels={"if_index":"1","interface":"ether1"}' \
  --data 'hours=1&bucket=60'
```

Hours must be within retention, bucket seconds 1–86400, with at most approximately 2000 requested buckets. Results aggregate minimum, maximum, average and count. Duplicate source timestamps are ignored. Retention is not a disk quota; physical downsampling is not implemented.
