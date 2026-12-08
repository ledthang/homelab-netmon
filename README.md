# Homelab Netmon

Lightweight network infrastructure monitoring for a low-resource Linux host. Native Go service, systemd deployment, proposed SQLite history and read-only API. No Docker, Grafana or separate Prometheus server required for the proposed MVP.

## Device adapters

| Device | Transport | Discovery status |
|---|---|---|
| MikroTik RouterOS x86 | SNMP v2c | Connectivity verified; extended OID discovery pending |
| Cisco Catalyst 2960X-24PS | SNMP v2c | Interfaces, counters, CPU, memory, environment and PoE observed |
| Aruba Instant AP-345 | SNMP v2c | AP, radio, SSID and client tables observed; RF field mapping incomplete |
| Mercury SE109P Pro | Local HTTP JSON | Independent exporter v0.1.0 live deployed |

Mercury integration consumes [se109p-pro-exporter v0.1.0](https://github.com/ledthang/se109p-pro-exporter/releases/tag/v0.1.0) at the local /api/v1/snapshot endpoint. No duplicated login or crawling, no source dependency.

## Design boundaries

- Read-only collectors, independent schedules, bounded requests and explicit per-source health/freshness.
- Keep historical counter observations separate from rates; account for reset, wrap and discontinuity.
- Never classify unavailable telemetry as zero or a disconnected port.
- Proposed local history retention: 30 days, configurable. Persist alerts with deduplication and recovery notifications.
- Avoid duplicating Pulse host/container/Proxmox monitoring. Existing security-monitoring workflows remain separate.
- Credentials and site-specific configuration stay outside source control, even in this private repository.
- Proposed resource target: less than 150 MiB RSS; measure after implementation.
- No service installed by this repository yet.

## Next steps

See [discovery inventory](docs/discovery.md) and [RouterOS discovery procedure](docs/routeros-discovery.md). Implementation follows verification of the remaining device-specific OIDs. Standard IF-MIB metrics can be shared across SNMP adapters.
