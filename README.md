# Homelab Netmon

[![CI](https://github.com/ledthang/homelab-netmon/actions/workflows/ci.yml/badge.svg)](https://github.com/ledthang/homelab-netmon/actions/workflows/ci.yml)

Lightweight, modular network monitoring with extensible device adapters and SNMP telemetry. A self-hosted dashboard, history and alerting are planned.

## Development status

Early development builds are available for Linux amd64 and arm64. Live integration testing is pending.

| Adapter | Transport | Current implementation |
|---|---|---|
| generic | SNMP v2c | System uptime, IF-MIB interfaces and counters |
| mikrotik | SNMP v2c | Generic + HOST-RESOURCES-MIB CPU and storage |
| cisco | SNMP v2c | Generic + CPU and PSE power budget/consumption |
| aruba | SNMP v2c | Generic interfaces; wireless mapping pending |
| se109p | HTTP JSON | Ports, PoE, raw packet counters, VLAN/PVID |

The Mercury adapter consumes [se109p-pro-exporter v0.1.0](https://github.com/ledthang/se109p-pro-exporter/releases/tag/v0.1.0) without duplicating switch authentication or HTTP crawling.

## Test a development build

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

Initial collection may take multiple seconds. The health endpoint returns 503 until all configured collection groups succeed. JSON retains last successful data on failure; examine group health and timestamps.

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

Go 1.22+. Run go mod tidy, go vet ./... and go test -race ./.... History, traffic-rate derivation, alerting, SNMPv3 configuration and dashboard are not implemented yet.

## Security

Only monitor devices you administer. SNMP v2c is unencrypted. Restrict management access and keep runtime inventory and credentials outside the repository. The read-only API has no authentication and defaults to loopback. Do not expose it directly to untrusted networks. Never commit raw discovery captures or private topology.
