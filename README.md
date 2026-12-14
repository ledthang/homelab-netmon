# Homelab Netmon

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[![CI](https://github.com/ledthang/homelab-netmon/actions/workflows/ci.yml/badge.svg)](https://github.com/ledthang/homelab-netmon/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ledthang/homelab-netmon)](https://github.com/ledthang/homelab-netmon/releases)
![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8)

A lightweight, read-only network infrastructure monitor for homelabs. Collect SNMP, vendor HTTP, DNS and IDS telemetry in one native Go process, visualize it in Netdata, and give AI agents restricted access through MCP. No Docker or Prometheus server required.

## Quick start

For a native installation, you need Linux (amd64 or arm64), systemd, administrator access, and at least one reachable device supported by an [adapter](#supported-adapters). Netdata and MCP are optional.

Download the architecture-specific binary, `deploy.tar.gz`, and `SHA256SUMS` from the same [release](https://github.com/ledthang/homelab-netmon/releases) into a fresh directory. Set `binary` to the filename you downloaded (`netmon-linux-arm64` on arm64). Check that **both** downloads report `OK` before installing:

```sh
binary=netmon-linux-amd64
verify_release() {
  for artifact in "$binary" deploy.tar.gz; do
    checksum=$(awk -v file="$artifact" '$2 == file { print; n++ } END { if (n != 1) exit 1 }' SHA256SUMS) || return 1
    printf '%s\n' "$checksum" | sha256sum --check --strict || return 1
  done
}
verify_release && chmod +x "$binary" && "./$binary" -version
```

For a native systemd installation:

```sh
tar -xzf deploy.tar.gz
sudo bash deploy/install.sh "./$binary"
sudoedit /etc/netmon/config.json
```

Use [example configuration](configs/example.json) as a template; for DNS nodes see the separate [AdGuard Home example](configs/adguardhome.example.json) and merge only the needed entries; replace documentation addresses, remove unused devices and set the local community-file paths. Create the referenced SNMP community files locally, owned by root:netmon with mode 0640. For a foreground test, stop any running Netmon service first and use a writable history path or disable SQLite.

```sh
sudo systemctl enable --now netmon
systemctl status netmon --no-pager
journalctl -u netmon -n 30 --no-pager
curl -fsS http://127.0.0.1:9877/healthz
```

Allow time for initial polling and at least two distinct successful samples for derived rates. A successful systemd start does not guarantee HTTP readiness; retry the health endpoint with a bounded timeout before evaluating the upgrade. Upgrade by verifying new artifacts, backing up local configuration and binary, rerunning the installer and restarting Netmon. The installer preserves configuration; uninstall retains configuration and credentials. For v0.4.1, upgrade both the collector binary and MCP modules from the same verified release.

## What's new in v0.4.1

The read-only MCP `operational_context` tool combines freshness-bounded device groups, selected operational gauges, active Netmon alarms and optional Netdata history from up to four exact Netmon chart IDs. Freshness limits now derive from collector group intervals. History requests use unaligned time windows and report populated, null and partial row counts separately from retrieval completeness. The tool preserves source timestamps and null samples; it does not infer incidents or causality. See [operational context](docs/correlation.md).

[Suricata monitoring](docs/suricata.md) consumes the upstream Corelight exporter for sensor health, capture throughput and loss, detection rates, flow creation, protocol flows, memory and ruleset telemetry. Guarded rate calculations, worker charts and optional alarms are included. Existing [AdGuard Home monitoring](docs/adguardhome.md) supports native DNS collection and cached cluster aggregation.

## Features

- Interface bandwidth, utilization, packet rates, link state, errors and discards where supported.
- Vendor-specific CPU, storage, memory, temperature, PoE, wireless and address allocation telemetry.
- Independent collection groups, bounded concurrency, freshness-aware health and cached snapshots.
- Optional SQLite history and Prometheus-compatible metrics.
- Netdata dashboards and optional availability, utilization and environmental alarms; native Netdata Discord notifications.
- Eight read-only MCP tools over authenticated Streamable HTTP, with HTTPS terminated at a reverse proxy.
- Native systemd deployment, Linux amd64/arm64 binaries and SHA256 checksums.

## Supported adapters

| Adapter | Transport | Telemetry |
|---|---|---|
| generic | SNMP v2c | System uptime, IF-MIB interfaces |
| mikrotik | SNMP v2c | Generic + CPU/storage; optional DHCP and pool usage |
| cisco | SNMP v2c | Generic + CPU/PoE budget; optional memory, temperature and per-port PSE |
| aruba | SNMP v2c | Generic + optional radio clients, utilization, noise floor and state |
| adguardhome | HTTPS JSON | DNS statistics and cached multi-node aggregation ([configuration guide](docs/adguardhome.md)) |
| suricata | HTTP(S) Prometheus text | Sensor health, capture, detection and flow statistics ([guide](docs/suricata.md)) |
| se109p | HTTP JSON | External collector: [SE109P Pro Exporter](https://github.com/ledthang/se109p-pro-exporter) |

Install and configure [SE109P Pro Exporter](https://github.com/ledthang/se109p-pro-exporter) separately for Mercury switches. Netmon consumes its snapshot API. See [adapter configuration](docs/configuration.md) and [optional enrichment](docs/vendor-enrichment.md).

## Architecture

```mermaid
flowchart LR
    SNMP[SNMP devices] --> N[Netmon]
    AGH[AdGuard Home nodes] --> N
    S[SE109P switch] --> E[SE109P exporter]
    E --> N
    IDS[Suricata] --> CE[Corelight exporter]
    CE --> N
    N --> H[(Optional SQLite)]
    N -->|metrics| D[Netdata]
    D --> A[Notifications]
    N --> M[Read-only MCP]
    D --> M
    M --> P[HTTPS reverse proxy]
    P --> C[Agent]
```

The arrows represent data flow, not connection initiation. See [architecture](docs/architecture.md) for collection and freshness behavior.

## Configuration and API

See [configuration reference](docs/configuration.md) for fields, defaults, endpoints and history queries.

| Endpoint | Default | Purpose |
|---|---|---|
| Netmon HTTP | 127.0.0.1:9877 | Snapshot, DNS detail, health, history and metrics |
| Netdata | 19999 | Optional dashboards, history and alerts |
| MCP HTTP | 127.0.0.1:9878/mcp | Authenticated agent tools |

Keep upstream APIs private. If a reverse proxy runs on a separate host, bind only to the management interface and permit the proxy IP through the firewall. Do not expose raw unauthenticated APIs to untrusted networks.

## Dashboard and agent integration

- [Netdata overview](docs/netdata.md) and [installation, profiles and notifications](deploy/netdata/README.md).
- [MCP HTTPS deployment](integrations/mcp/README.md): native Python 3.9+ systemd service, mandatory bearer token, no pip dependencies.

## Validation and limitations

Suricata adapter has automated parser, rate and HTTP tests. MCP discovery, freshness boundaries, historical timestamp validation and null handling are covered by automated tests. Verify operational context and history retrieval against the local Netdata installation after upgrades. See the [Suricata guide](docs/suricata.md) for supported exporter metrics and omissions.

AdGuard Home v1.0.0 compatibility, cluster aggregation, Netdata chart integration and read-only MCP calls have been validated. Live degraded/recovery notification transitions and DNS-specific SQLite history have not been independently validated.

SNMP and vendor HTTP collection, packet-rate charts, wireless noise floor, environmental telemetry and read-only MCP integration have been validated. ARM64 is cross-compiled, not hardware validated.

Vendor-derived rates are best-effort; see [rate limitations](docs/architecture.md). Missing samples are not zero. SNMPv3, standalone alert delivery and SQLite hard quotas are not implemented. See [changelog](CHANGELOG.md) for release notes.

## Security

Only monitor devices you administer. SNMP v2c is unencrypted. Use restricted management networks, least privilege, protected credential files and trusted TLS certificates. MCP is read-only but exposes sensitive telemetry, including DNS client identifiers and domains; restrict it to authorized clients. Never commit real inventories, raw captures, tokens or webhook URLs.

## Development

Go 1.22+ and Python 3.9+ for MCP. Run:

```sh
go mod tidy
go vet ./...
go test -race ./...
python3 -m unittest discover -s integrations/mcp -v
```

Use Conventional Commits. Main-branch builds are prereleases by default. An explicit change to VERSION on main or a version tag requests a stable release after tests. Stable tags are never overwritten. See [discovery notes](docs/discovery.md) and [architecture](docs/architecture.md).

## License

[MIT](LICENSE).
