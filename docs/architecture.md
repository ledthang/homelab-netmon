# Architecture

A single native process with compile-time registered adapters, not dynamically loaded plugins.

- model: device identity, observations, typed measurements, freshness and capabilities.
- adapter: shared collection contract; vendor packages depend on model and transport, never on storage or UI.
- transport: reusable SNMP and HTTP JSON clients; bounded timeouts and response sizes.
- core: adapter registry, independent schedules, serialized polling per device, bounded cross-device concurrency, cache and health.
- storage: optional SQLite history for selected gauges, with configurable retention.
- api: read-only normalized snapshots; loopback by default.
- visualization and alerting: optional external Netdata Agent, with chart profiles and health templates; notifications are handled by Netdata.
- agent integration: separate read-only Streamable HTTP MCP service, with bearer authentication and reverse-proxy TLS.

Adapters declare collection groups and default intervals. Runtime configuration selects adapter and credentials per device. Failed groups preserve last successful observations but expose failure and freshness separately. Unsupported metrics are absent, never represented as zero. Counters retain integer precision; rates require two valid samples and reset/discontinuity checks. SNMP rates use IF-MIB metadata, while SE109P uses separate upstream timestamps and observed link/uptime guards. Undetected resets remain possible.

The SE109P adapter consumes [SE109P Pro Exporter](https://github.com/ledthang/se109p-pro-exporter) via its versioned JSON API. Install and operate the exporter using its own documentation. Netmon derives best-effort packet rates from upstream timestamps and observed link/uptime changes; unknown counter width and unreported resets limit accuracy. No wrap is inferred and basic/detail categories are not summed.

## DNS collection and aggregation

AdGuard Home nodes use native read-only HTTPS requests. Logical clusters consume immutable member cache snapshots rather than making additional requests. A bounded coalescing channel triggers recomputation after member updates (including failures), with a 15-second periodic freshness fallback. Cluster coverage is distinct from collection success. Aggregate totals are withheld unless all members are covered. DNS windows are gauges, not counters; no delta-derived instantaneous query rate is produced.

Sensitive bounded DNS rankings live in adapter detail attached to observations, excluded from generic JSON snapshots, SQLite and Prometheus labels. A dedicated read-only endpoint exposes fresh detail to authorized consumers. See [AdGuard Home](adguardhome.md) for truncation and identity limitations.

## Suricata sensor collection

The Suricata adapter consumes a bounded allowlist of Prometheus text metrics from the upstream Corelight exporter. It does not access the command socket directly. Rate baselines are cleared after failed collection; uptime, interval, counter and series-membership guards suppress invalid deltas. Aggregate and worker measurements are separate. See [Suricata](suricata.md) for capture-mode semantics and limitations.

## Public repository boundary

Use documentation addresses and synthetic fixtures only. Never commit actual inventory, capture files, credentials, MAC addresses, private topology, or notification destinations. A gitignore is only a convenience, not a security boundary. No device-specific configuration is compiled into the application.
