# Configuration and API

Netmon reads JSON from `-config` (default `config.json`; systemd uses `/etc/netmon/config.json`). Unknown fields are rejected. See [example](../configs/example.json).

| Field | Default / meaning |
|---|---|
| Listen | 127.0.0.1:9877 |
| Devices | 1–64 configured devices, unique nonempty IDs |
| Clusters | Optional, at most 16 logical DNS clusters |
| HistoryPath | /var/lib/netmon/history.db |
| RetentionDays | 7 (1–90) |
| DisableHistory | false; set true when Netdata is the sole history store |

Each device needs ID and Adapter. SNMP adapters need Host and CommunityFile, with optional Port (default 161). The se109p adapter needs Endpoint (the snapshot URL from [SE109P Pro Exporter](https://github.com/ledthang/se109p-pro-exporter), not the switch URL). Refer to the exporter repository for installation and configuration. CiscoEnrichment, ArubaEnrichment and MikroTikEnrichment default to false; see [vendor enrichment](vendor-enrichment.md). Restart Netmon after changes.

### AdGuard Home

Use `Adapter: adguardhome`, `Endpoint` (trusted HTTPS base URL), `Username`, `PasswordFile` and optional `WindowHours` (default 24, range 1–2160; the server must support the requested bucket window). Each cluster entry has `ID`, `Members` (nonempty unique AdGuard Home device IDs), and `WindowHours` (default 24, matching all member windows). Cluster IDs must not collide with device IDs. See [DNS configuration and semantics](adguardhome.md) and [example](../configs/adguardhome.example.json).

## Read-only endpoints

| Endpoint | Behavior |
|---|---|
| GET /healthz | 200 when all required groups are healthy/fresh, otherwise 503 |
| GET /api/v1/snapshot | Per-device group states and last successful observations |
| GET /metrics | Prometheus text gauges, omitting unhealthy/stale group telemetry |
| GET /api/v1/dns?device=ID | Fresh bounded DNS detail for a node or cluster; 404 for unknown/non-DNS device, 503 when unavailable |
| GET /api/v1/history | Aggregated SQLite samples; 503 when disabled |

Snapshots retain older values on failure. Check Healthy and LastSuccess, not merely the presence of a metric. Optional groups do not gate readiness. DNS cluster completeness is a separate coverage metric: successful aggregation alone does not imply every member is online. DNS detail is excluded from generic snapshots, may contain sensitive identifiers, and must remain private.

## History

The systemd StateDirectory holds the default SQLite database. Retention pruning runs periodically. The database stores selected gauges, including bandwidth, unicast/multicast/broadcast rates, CPU/storage, PoE, interface status and selected DNS window/coverage gauges. Not every exported metric is retained. Netdata can retain additional metrics separately.

```sh
curl -G http://127.0.0.1:9877/api/v1/history \
  --data-urlencode 'device=router' \
  --data-urlencode 'metric=interface_rx_rate' \
  --data-urlencode 'labels={"if_index":"1","interface":"ether1"}' \
  --data 'hours=1&bucket=60'
```

Hours must be within retention, bucket seconds 1–86400, with at most approximately 2000 requested buckets. Results aggregate minimum, maximum, average and count. Duplicate source timestamps are ignored. Retention is not a disk quota; physical downsampling is not implemented.

## Suricata (development)

Use `Adapter: suricata`, `Endpoint` (full Corelight exporter metrics URL) and optional `CaptureMode: af_packet` to enable AF_PACKET drop ratios. See [Suricata](suricata.md). No additional credentials are required by the adapter; restrict the exporter using network ACLs or a private HTTPS endpoint.
