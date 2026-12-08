# AdGuard Home

Native HTTPS collector using the official [AdGuard Home API](https://github.com/AdguardTeam/AdGuardHome/blob/master/openapi/openapi.yaml). Related implementations reviewed: [adguard-exporter](https://github.com/henrywhitaker3/adguard-exporter), [AGHexporter](https://github.com/t0mer/AGHexporter) and [AGHDashboard](https://github.com/bmiller/AGHDashboard). No external exporter or copied implementation.

## Configuration

See the [standalone example](../configs/adguardhome.example.json). Merge these entries into existing configuration (do not replace other devices):

```json
{
  "Devices": [
    {"ID":"dns1","Adapter":"adguardhome","Endpoint":"https://dns1.example.net","Username":"monitor","PasswordFile":"/etc/netmon/dns1.password","WindowHours":24},
    {"ID":"dns2","Adapter":"adguardhome","Endpoint":"https://dns2.example.net","Username":"monitor","PasswordFile":"/etc/netmon/dns2.password","WindowHours":24}
  ],
  "Clusters": [{"ID":"dns","Members":["dns1","dns2"],"WindowHours":24}]
}
```

Use trusted HTTPS certificates and protected root:netmon 0640 password files. Basic auth credentials may have administrative privileges in AGH; Netmon only sends GET requests and refuses redirects. Each node polls status and stats every 30 seconds; stats configuration is checked before every stats request. Statistics must be enabled and retained for the requested window. The recent parameter uses milliseconds. A mismatched bucket count or sum is rejected; no fallback to incompatible retention windows.

## Aggregation and metric semantics

The cluster is a logical device using cached member observations, without extra HTTP requests. Member success or failure triggers a coalesced aggregation; a 15-second periodic fallback handles stale data. It exposes configured, online and covered counts and a completeness flag. Totals and ratios are withheld whenever coverage is incomplete. Cluster collection health means aggregation executed, not that all nodes are online; check dns_cluster_complete. The filtering block ratio excludes parental and safe browsing categories. Processing time is converted from seconds to milliseconds; combined latency is an approximate query-weighted mean. Statistics are rolling/windowed gauges, not lifetime counters or instantaneous QPS. Clock/bucket boundary differences can affect alignment. Do not combine forwarding-chain nodes if unique client queries are required: requests can be counted at multiple nodes.

## DNS detail API and MCP

Netdata and selected SQLite metrics are included; existing MCP snapshot and chart tools can inspect them. Top clients, queried/blocked domains and upstream responses/latencies are available from GET /api/v1/dns?device=ID and the read-only dns_statistics MCP tool. Detail stays in memory only, excluded from generic snapshots, SQLite and Prometheus labels. Results are capped at 100 entries per list; cluster rankings are approximate lower bounds from truncated node lists, exact-name client identity is not guaranteed globally unique. Domain names are normalized case-insensitively. Upstream latency is response-weighted over reported entries with available latency. Complete indicates all members supplied detail fields, not exhaustive rankings. Partial detail is explicitly marked incomplete. Restrict access to this sensitive API; names are untrusted input. No query-log ingestion.

## Dashboard, alarms and acceptance

Merge new Netdata selectors and install the updated profile and optional health alarm together. The cluster degraded alarm triggers on sustained incomplete coverage and clears on recovery. dns_window_avg_qps is the window total divided by window duration, not real-time QPS. Multiple simultaneous windows and true instantaneous QPS remain deferred: rolling totals cannot be safely differenced. The existing required collection health endpoint remains distinct from cluster completeness.

Live acceptance: two v1.0.0 nodes, complete cluster, 32 DNS charts, CLEAR registered alarm, seven MCP tools and three successful DNS detail calls. Netdata history was used with SQLite disabled. Live degraded/recovery notifications were not exercised.

```sh
curl -fsS http://127.0.0.1:9877/metrics | grep '^netmon_dns_'
curl -fsS 'http://127.0.0.1:9877/api/v1/dns?device=dns' | jq '{Device, complete: .Detail.complete, approximate: .Detail.approximate, clients: (.Detail.top_clients | length)}'
```

Use aggregate counts for diagnostic reports instead of publishing raw DNS identifiers.
