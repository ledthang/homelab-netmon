# Changelog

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

