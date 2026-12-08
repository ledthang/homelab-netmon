# Changelog

## v0.2.0 — AdGuard Home monitoring

### Added

- Native HTTPS JSON adapter with protected password files, system CA verification, bounded requests and no redirects.
- Configurable per-node statistics windows and logical multi-node DNS clusters. Cache updates trigger coalesced aggregation; periodic fallback expires stale data.
- Windowed queries, filtering blocks, block ratio, query-weighted latency, average QPS, node coverage and protection status. Incomplete clusters withhold aggregate totals.
- Bounded in-memory top clients, queried/blocked domains and upstream response/latency statistics via `/api/v1/dns` and the seventh read-only MCP tool, `dns_statistics`.
- Netdata DNS charts, optional cluster degraded alarm and selected SQLite DNS gauges.

### Validation

- Two AdGuard Home v1.0.0 nodes and one logical cluster live validated on Linux amd64: 32 DNS charts, complete coverage, all three DNS detail responses and seven-tool HTTPS MCP discovery. Existing network health and chart history calls succeeded.
- Cluster degraded alarm registered and CLEAR. Partial coverage tested in unit tests; live failure/recovery and notification delivery for this alarm were not exercised.
- Netdata history validated; SQLite intentionally disabled in the live DNS deployment. DNS-specific SQLite history was not independently live validated.
- Release workflow requires Go vet, race tests and Python MCP tests; arm64 is cross-compiled, not hardware validated.

### Limitations and upgrade

- Rankings are approximate, capped at 100 entries, and may omit names outside node top lists. Client names are not globally unique identities. Upstream and cluster means are approximate weighted statistics.
- Forwarding chains can double-count DNS workload. Window averages are not instantaneous QPS; simultaneous multiple windows are not implemented.
- DNS details contain sensitive names. Keep raw APIs private and restrict MCP access. No raw query log ingestion or high-cardinality DNS metric labels.
- Preserve existing configuration, secrets and history; upgrade the binary, Netdata selector/profile/optional alarm, and both MCP Python modules. See the [DNS guide](docs/adguardhome.md).

## v0.1.0 — initial release

### Features

- SNMP v2c generic, MikroTik, Cisco and Aruba adapters; HTTP JSON Mercury SE109P Pro adapter via the separate exporter.
- Interface bandwidth, utilization, guarded packet rates, errors/discards, PoE and optional vendor telemetry.
- Optional SQLite gauge history, JSON and Prometheus APIs, Netdata profiles and alert templates.
- Read-only Streamable HTTP MCP with bearer authentication and HTTPS reverse-proxy deployment.
- Native systemd deployment and checksummed Linux amd64/arm64 assets.

### Validation

- Four adapters, 20 collection groups, Netdata history and dashboards on one Linux amd64 deployment.
- SNMP packet-rate charts, Aruba signed noise floor, 144 Mercury packet-rate series and 72 Mercury packet charts.
- Cisco environmental warning observed; Discord delivery reported working. Hermes discovered six tools over HTTPS.
- Automated Go race tests, vet and MCP tests are required by the release workflow.

### Known limitations

- Mercury packet rates are best-effort; unknown counter width, unreported resets and rollover may affect measurements. No inferred wrap or aggregate across basic/detail categories.
- Optional telemetry depends on firmware. SNMPv3 and standalone notification delivery are not implemented.
- Discord recovery transition and arm64 hardware operation have not been independently live validated.
- SQLite history stores selected gauges only. No hard disk quota or physical downsampling.
- TLS terminates at a reverse proxy; protect all management endpoints and credentials.

