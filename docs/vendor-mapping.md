# Vendor mapping

Cisco CPU: CISCO-PROCESS-MIB cpmCPUTotal5minRev (.1.3.6.1.4.1.9.9.109.1.1.1.1.8), percent. PoE main PSE table: POWER-ETHERNET-MIB .1.3.6.1.2.1.105.1.3.1.1, columns 2 (capacity watts) and 4 (consumption watts). Group index is not ifIndex. Live validated on one deployment; use generic adapter if required vendor tables are unsupported. See [Cisco enrichment](cisco-enrichment.md).

Aruba inherits generic IF-MIB and optionally collects radio clients, utilization, status and noise floor from the Instant radio table. See [vendor enrichment](vendor-enrichment.md).

Mercury exporter v0.1.0: ports, PoE, detailed packet observations and VLAN/PVID. Raw packet observations remain gauges; separate guarded packet-rate gauges are derived without inferring wraps. The upstream group's timestamp is preserved. Configuration freshness permits the upstream default 300s interval.

References: RFC 3621, CISCO-PROCESS-MIB, upstream SE109P exporter protocol documentation.
