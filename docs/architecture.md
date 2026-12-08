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

## Public repository boundary

Use documentation addresses and synthetic fixtures only. Never commit actual inventory, capture files, credentials, MAC addresses, private topology, or notification destinations. A gitignore is only a convenience, not a security boundary. No device-specific configuration is compiled into the application.
