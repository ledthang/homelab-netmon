# Optional vendor telemetry

Enable the following per-device JSON boolean fields only on the corresponding adapter:

| Adapter | Field | Optional groups |
|---|---|---|
| cisco | CiscoEnrichment | memory, temperature, poe_ports, poe_port_power |
| aruba | ArubaEnrichment | radios |
| mikrotik | MikroTikEnrichment | dhcp, ip_pools |

All default to false. Optional group failures are visible in group_up and snapshot but do not gate device_up or /healthz. A group that reports no supported measurements is unhealthy, not a zero sample. Polls are serialized within each device, so optional timeouts may still delay required groups; monitor freshness before enabling on slow agents. Vendor capabilities differ by firmware. No automatic fallback to alternate OIDs.

Aruba radio table: .1.3.6.1.4.1.14823.2.3.3.1.2.2.1. Radio identity is AP MAC plus radio index; utilization windows remain separate. No client identities are collected. MikroTik DHCP lease scalar: .1.3.6.1.4.1.14988.1.1.6.1.0; IP pool table: .1.3.6.1.4.1.14988.1.1.23.1.1. Used addresses are not pool capacity, so a percentage is intentionally unavailable. See [Cisco enrichment](cisco-enrichment.md).

## Read-only agent integration

An agent such as Hermes can use HTTP GET against Netmon /api/v1/snapshot, /healthz and /metrics. For history when SQLite is disabled, use the Netdata /api/v1/charts and /api/v1/data endpoints. The snapshot preserves last successful observations; always check Healthy, LastSuccess and expected interval before interpreting them. No write endpoints or remote execution are required. Keep the Netmon API on loopback; remote agent access requires a separately configured authenticated, restricted transport. A read-only HTTPS MCP service is available in [integrations/mcp](../integrations/mcp/README.md).

## Acceptance

Check each optional group independently, compare observed values with device CLI, verify chart units and dimensions, confirm required readiness remains healthy, and verify alert state transitions on a controlled test instance. Do not intentionally disconnect production interfaces to test alerts.

## Aruba noise floor acceptance

The Instant radio table column 6 is normalized to negative dBm: signed readings are preserved and positive magnitudes are negated. Live SNMP discovery confirmed positive magnitudes 97–98; LibreNMS also documents a positive example (https://mibs.librenms.org/mib/arubaos/AI-AP-MIB/). Zero and magnitudes above 150 are omitted. Verify the normalized metric and chart:

```sh
curl -fsS http://127.0.0.1:9877/metrics | grep '^netmon_radio_noise_floor'
curl -fsS http://127.0.0.1:19999/api/v1/charts | jq -r '.charts | to_entries[] | select(.value.context == "prometheus.netmon.radio_noise_floor") | .key'
```

If no metric is present, walk .1.3.6.1.4.1.14823.2.3.3.1.2.2.1.6 on the AP using local protected SNMP credentials. Compare the returned ASN.1 type, value and index with neighboring radio columns. Do not substitute zero for an unsupported sensor. Other ASN.1 types remain unsupported.
