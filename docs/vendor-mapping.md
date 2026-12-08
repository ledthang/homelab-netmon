# Vendor mapping

Cisco CPU: CISCO-PROCESS-MIB cpmCPUTotal5minRev (.1.3.6.1.4.1.9.9.109.1.1.1.1.8), percent. PoE main PSE table: POWER-ETHERNET-MIB .1.3.6.1.2.1.105.1.3.1.1, columns 2 (capacity watts) and 4 (consumption watts). Group index is not ifIndex. Live validated on one deployment; use generic adapter if required vendor tables are unsupported. See [Cisco enrichment](cisco-enrichment.md).

Aruba inherits generic IF-MIB and optionally collects radio clients, utilization, status and noise floor from the Instant radio table. See [vendor enrichment](vendor-enrichment.md).

For Mercury device telemetry and field mappings, see [SE109P Pro Exporter](https://github.com/ledthang/se109p-pro-exporter). Netmon-specific rate semantics are described in [architecture](architecture.md).

References: RFC 3621, CISCO-PROCESS-MIB, the linked upstream repository.
