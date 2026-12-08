# Homelab Netmon

Modular, lightweight network monitoring for Linux. Vendor adapters normalize observations into a shared model; the core owns scheduling, health and storage. No site inventory or secrets are included.

## Status

Early development, not yet a production service.

| Adapter | Transport | Status |
|---|---|---|
| Generic IF-MIB | SNMP | Foundation in development |
| MikroTik RouterOS | SNMP | Discovery complete for MVP |
| Cisco Catalyst | SNMP | Planned |
| Aruba Instant | SNMP | Planned |
| Mercury SE109P Pro | HTTP JSON | Upstream [exporter v0.1.0](https://github.com/ledthang/se109p-pro-exporter/releases/tag/v0.1.0) available |

See [architecture](docs/architecture.md) and [discovery](docs/discovery.md).

## Development

Go 1.22+. Run go test ./... to test the foundation. Runtime deployment is not yet available.

## Security

Only monitor devices you administer. Keep inventory, credentials, real device identifiers, raw captures and webhook URLs out of Git. SNMP v2c is unencrypted; restrict access to the management network. Prefer SNMPv3 where supported. The intended API defaults to loopback and is read-only.
