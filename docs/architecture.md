# Architecture

A single native process with compile-time registered adapters, not dynamically loaded plugins.

- model: device identity, observations, typed measurements, freshness and capabilities.
- adapter: shared collection contract; vendor packages depend on model and transport, never on storage or UI.
- transport: reusable SNMP and HTTP JSON clients; bounded timeouts and response sizes.
- core: adapter registry, independent schedules, serialized polling per device, bounded cross-device concurrency, cache and health.
- storage: optional history backend, with configurable retention. SQLite is planned, not yet implemented.
- api: read-only normalized snapshots; loopback by default.
- alerting: stateful deduplication and recovery, independent notification adapters.
- web: embedded dashboard, consuming the same API.

Adapters declare collection groups and default intervals. Runtime configuration selects adapter and credentials per device. Failed groups preserve last successful observations but expose failure and freshness separately. Unsupported metrics are absent, never represented as zero. Counters retain integer precision; rates require two valid samples and reset/discontinuity checks.

The SE109P adapter consumes the independently deployed exporter via its versioned JSON API. It does not authenticate to the switch or duplicate its collector.

## Public repository boundary

Use documentation addresses and synthetic fixtures only. Never commit actual inventory, capture files, credentials, MAC addresses, private topology, or notification destinations. A gitignore is only a convenience, not a security boundary. No device-specific configuration is compiled into the application.
