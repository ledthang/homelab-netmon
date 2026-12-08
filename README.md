# Homelab Netmon

[![CI](https://github.com/ledthang/homelab-netmon/actions/workflows/ci.yml/badge.svg)](https://github.com/ledthang/homelab-netmon/actions/workflows/ci.yml)

Lightweight, modular network monitoring with extensible device adapters and SNMP telemetry. Includes derived interface traffic rates and optional SQLite history; optional Netdata visualization via /metrics. Optional Netdata health templates provide alerting.

## Release status

The initial v0.1.0 feature scope has passed live acceptance on one Linux amd64 deployment. Builds are provided for Linux amd64 and arm64; arm64 is cross-compiled, not hardware validated. Device and firmware-specific capabilities may differ.

| Adapter | Transport | Current implementation |
|---|---|---|
| generic | SNMP v2c | System uptime, IF-MIB interfaces and counters |
| mikrotik | SNMP v2c | Generic + HOST-RESOURCES-MIB CPU and storage; optional DHCP and IP pool usage |
| cisco | SNMP v2c | Generic + CPU and PSE power budget/consumption; optional memory, temperature and per-port PSE |
| aruba | SNMP v2c | Generic interfaces; optional radio clients, utilization, noise and state |
| se109p | HTTP JSON | Ports, PoE, raw counters and guarded packet rates, VLAN/PVID |

The Mercury adapter consumes [se109p-pro-exporter v0.1.0](https://github.com/ledthang/se109p-pro-exporter/releases/tag/v0.1.0) without duplicating switch authentication or HTTP crawling.

## Quick start

Download the architecture-specific netmon binary, SHA256SUMS and deploy.tar.gz from the same [release](https://github.com/ledthang/homelab-netmon/releases) into a fresh directory. Verify assets before installing or running.

```sh
sha256sum --ignore-missing -c SHA256SUMS
chmod +x netmon-linux-amd64
./netmon-linux-amd64 -version
```

Use [configs/example.json](configs/example.json) as a template. Set real device addresses and protected community-file paths locally. Only configured devices are polled. A foreground test is recommended before enabling systemd:

```sh
./netmon-linux-amd64 -config /path/to/config.json
```

In another terminal:

```sh
curl -i http://127.0.0.1:9877/healthz
curl -s http://127.0.0.1:9877/api/v1/snapshot
```

Initial collection may take multiple seconds. The health endpoint returns 503 until all required collection groups succeed. JSON retains last successful data on failure; examine group health and timestamps.

## Native systemd deployment

After verifying assets, extract deploy.tar.gz and run the installer as root:

```sh
tar -xzf deploy.tar.gz
sudo bash deploy/install.sh ./netmon-linux-amd64
sudoedit /etc/netmon/config.json
```

Create the community files referenced by the configuration, owned by root:netmon with mode 0640. Keep secrets out of shell history and Git. Stop any foreground test before starting the service.

```sh
sudo systemctl enable --now netmon
systemctl status netmon --no-pager
journalctl -u netmon -n 30 --no-pager
```

The installer preserves existing configuration. Upgrade by verifying new assets, rerunning the installer and restarting netmon. The uninstall script retains configuration and credentials.

## Architecture

See [architecture](docs/architecture.md), [discovery](docs/discovery.md) and [vendor mapping](docs/vendor-mapping.md). Shared SNMP transport uses GoSNMP. Vendor adapters normalize device observations; the scheduler and cache are vendor-independent.

## Development

Go 1.22+. Run go mod tidy, go vet ./... and go test -race ./.... SNMPv3 configuration and standalone alert delivery are not implemented. Netdata curated charts and optional health templates are provided.

## Security

Only monitor devices you administer. SNMP v2c is unencrypted. Restrict management access and keep runtime inventory and credentials outside the repository. The read-only API has no authentication and defaults to loopback. Do not expose it directly to untrusted networks. Never commit raw discovery captures or private topology.

## History

Default database: /var/lib/netmon/history.db (systemd StateDirectory). Default retention: 7 days; set RetentionDays (1–90), HistoryPath, or DisableHistory in JSON. The history backend stores selected gauges, not every raw counter. SQL aggregation returns min/max/average/count per requested time bucket. Physical downsampling and a hard disk quota are not implemented. History failures are logged separately from collection health.

Example:

```sh
curl -G http://127.0.0.1:9877/api/v1/history \\
 --data-urlencode 'device=router' \\
 --data-urlencode 'metric=interface_rx_rate' \\
 --data-urlencode 'labels={"if_index":"1","interface":"ether1"}' \\
 --data 'hours=1&bucket=60'
```

Rates are derived only across consecutive successful samples. Counter64 decreases and changed link/discontinuity metadata suppress rates. Counter32 fallback requires known speed and a sample interval that precludes multiple wraps; wrap inference is conditional, not proof of no reset. Missing rates are not zero. Mercury already reports instantaneous rates and is not converted to synthetic byte counters. Storage writes are batched per observation and duplicate upstream timestamps are ignored.

## Visualization

Use [Netdata integration](docs/netdata.md) for dashboards and historical charts. Netmon remains usable without Netdata through its JSON and Prometheus APIs. SQLite history can be disabled to avoid storing the same data twice. See [deployment templates](deploy/netdata/README.md) and [optional vendor telemetry](docs/vendor-enrichment.md).

## Agent integration

Use the [read-only Streamable HTTP MCP service](integrations/mcp/README.md) behind an HTTPS reverse proxy for device snapshots, health, alarms and bounded Netdata history. Native systemd deployment with bearer authentication; the local backend defaults to loopback port 9878.

## Release acceptance

Live deployment evidence (2026-12-08): four device adapters and 20 collection groups healthy; Cisco thermal WARNING observed through MCP; HTTPS Hermes discovered six read-only tools. SNMP packet rates validated on three adapters (176 series at one snapshot, 88 Netdata charts). Aruba noise floor normalized from positive magnitude and both radio charts validated. Mercury packet rates validated (144 series, 72 charts across six active ports). Discord delivery reported working by the operator; recovery transitions were not separately evidenced. Mercury counter width and unreported reset semantics remain unknown; rates are best-effort and no wrap is inferred. See [release notes](CHANGELOG.md).
