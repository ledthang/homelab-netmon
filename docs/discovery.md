# Discovery status

## RouterOS

A RouterOS x86 7.25.2 SNMP agent returned standard system, IF-MIB, ifXTable and HOST-RESOURCES-MIB data. Counter64 octets are present. Interface indexes are sparse; do not assume contiguous numbering. Administrative down is distinct from operational down. Zero reported speed means utilization cannot be computed for that interface. Preserve counter discontinuity information where available.

Additional bridge, ARP and LLDP walks timed out; a subsequent sysUpTime GET succeeded. These tables are not part of the initial adapter scope. Enterprise OID semantics require verification against vendor MIB definitions before use.

## Cisco and Aruba

Standard interface collection and optional Cisco PoE/environmental and Aruba wireless telemetry have been live tested on one deployment. Aruba radio noise floor was observed as positive magnitude and is normalized to negative dBm. Other firmware requires validation. See [vendor mapping](vendor-mapping.md).

## Mercury

Use the upstream SE109P Pro exporter v0.1.0. It exposes /api/v1/snapshot with group health, timestamps and cached observations. HTTP 503 can contain a valid partial snapshot. Do not treat stale groups as current. Firmware-specific raw counters are not guaranteed monotonic. Best-effort packet rates have been live validated; no wrap is inferred, and basic/detailed categories are not summed.

## References

- IF-MIB: https://www.rfc-editor.org/rfc/rfc2863
- HOST-RESOURCES-MIB: https://www.rfc-editor.org/rfc/rfc2790
- GoSNMP: https://github.com/gosnmp/gosnmp
- Prometheus SNMP exporter: https://github.com/prometheus/snmp_exporter
- SE109P exporter: https://github.com/ledthang/se109p-pro-exporter

No raw discovery output is retained in this repository.
