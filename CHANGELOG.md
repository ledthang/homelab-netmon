# Changelog

## v0.4.1 — operational context integrity

- Request unaligned Netdata history to keep returned timestamps within the requested absolute window; validate exclusive start and inclusive end boundaries.
- Expose collector group intervals in snapshot responses and derive MCP freshness limits from the declared collection cadence. Retain conservative legacy fallback for older collectors; invalid or missing interval metadata fails closed.
- Report freshness policy, reason and limits, and expand the operational gauge allowlist for supported infrastructure telemetry.
- Distinguish retrieval completeness from sample coverage using per-chart row counts, populated/null/partial counts, populated row ratios and bounded failure reasons. Preserve missing data and numeric zeros without interpolation or zero filling.
- Add regression tests for freshness boundaries, timestamp gaps, empty history, malformed responses, JSON-RPC dispatch and history metadata.
- Upgrade both the collector binary and MCP modules from the same verified release. Preserve configuration and credentials; allow initial polling to complete before evaluating readiness.

## v0.4.0 — bounded operational context

- Add the eighth read-only MCP tool, `operational_context`, for cross-source infrastructure, DNS and Suricata situational awareness.
- Include collection timestamps, age, health, freshness and allowlisted gauges; stale or unhealthy observations do not contribute metric values. Include active Netmon alarms while preserving unavailable alarm data as null.
- Add optional historical evidence for 1–4 exact Netmon chart IDs over a shared absolute time window (60 seconds to 24 hours, 2–120 points). Preserve per-chart timestamps and null samples; do not interpolate, zero-fill, or infer causality.
- Keep the tool stateless and on-demand. No new background jobs, persistent incident state, notifications, raw DNS rankings or packet payloads.
- CI validates eight-tool discovery, input bounds, freshness handling and historical response semantics. See v0.4.1 for subsequent history alignment and freshness fixes.
## v0.3.1 — MCP alarm visibility fix

- Use the bare Netdata `?all` query flag rather than `?all=` so `list_alarms` and `network_health` include CLEAR alarms as documented.
- Add a regression test for the exact request URL and mixed alarm states; retain filtering to Netmon alarms.
- Update MCP server version. Existing installations of v0.3.0 can update the MCP modules and restart the MCP service without changing collector configuration or Netdata history.

## v0.3.0 — Suricata monitoring

- Add a native adapter for Corelight Suricata Exporter v0.6.2 Prometheus text metrics over HTTP(S), with bounded parsing, no redirects and request timeouts.
- Add sensor uptime, capture and decoder rates, weighted AF_PACKET drop ratios, worker rates, detection and protocol flow rates, ruleset gauges and global memory statistics.
- Guard rates against observed restarts, invalid intervals, counter decreases and series membership changes. Failed collections reset the baseline.
- Add Netdata selectors, chart profiles and optional capture loss, rules failed and alert overflow alarms; selected unlabeled gauges support optional SQLite history.
- Reuse existing read-only MCP snapshot, health and history tools; no new exporter or incident ingestion service.
- Automated adapter tests and build passed. End-to-end dashboard, alarm and MCP acceptance remain pending. Active flow gauges, application transactions/parser errors and non-AF_PACKET drop ratios are excluded.
- Upgrade the binary and matching Netdata profile, selectors and optional alarms. Preserve local configuration and credentials. See [Suricata guide](docs/suricata.md).

## v0.2.0 — AdGuard Home monitoring

### Added

- Native HTTPS JSON adapter with protected password files, system CA verification, bounded requests and no redirects.
- Configurable per-node statistics windows and logical multi-node DNS clusters. Cache updates trigger coalesced aggregation; periodic fallback expires stale data.
- Windowed queries, filtering blocks, block ratio, query-weighted latency, average QPS, node coverage and protection status. Incomplete clusters withhold aggregate totals.
- Bounded in-memory top clients, queried/blocked domains and upstream response/latency statistics via `/api/v1/dns` and the seventh read-only MCP tool, `dns_statistics`.
- Netdata DNS charts, optional cluster degraded alarm and selected SQLite DNS gauges.

### Validation

- AdGuard Home v1.0.0 compatibility, cluster aggregation, DNS detail API, Netdata and MCP integration validated.
- Cluster degraded alarm registered and CLEAR. Partial coverage tested in unit tests; live failure/recovery and notification delivery for this alarm were not exercised.
- Netdata history validated. DNS-specific SQLite history has not been independently live validated.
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

- SNMP and HTTP adapter collection, Netdata history and dashboard integration validated.
- SNMP and Mercury packet-rate charts and Aruba signed noise floor validated.
- Environmental alarm evaluation and HTTPS MCP integration validated; live recovery delivery requires separate validation.
- Automated Go race tests, vet and MCP tests are required by the release workflow.

### Known limitations

- Mercury packet rates are best-effort; unknown counter width, unreported resets and rollover may affect measurements. No inferred wrap or aggregate across basic/detail categories.
- Optional telemetry depends on firmware. SNMPv3 and standalone notification delivery are not implemented.
- Discord recovery transition and arm64 hardware operation have not been independently live validated.
- SQLite history stores selected gauges only. No hard disk quota or physical downsampling.
- TLS terminates at a reverse proxy; protect all management endpoints and credentials.

