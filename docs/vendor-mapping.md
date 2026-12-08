# Vendor mapping

Cisco CPU: CISCO-PROCESS-MIB cpmCPUTotal5minRev (.1.3.6.1.4.1.9.9.109.1.1.1.1.8), percent. PoE main PSE table: POWER-ETHERNET-MIB .1.3.6.1.2.1.105.1.3.1.1, columns 2 (capacity watts) and 4 (consumption watts). Group index is not ifIndex. Live adapter validation pending; use generic adapter if tables are unsupported.

Aruba adapter currently inherits generic IF-MIB only. Wireless tables require firmware-specific verification; no guessed client counts.

Mercury exporter v0.1.0: ports, PoE, detailed packet observations and VLAN/PVID. Raw packet counters are gauges pending verified rollover semantics. The upstream group's timestamp is preserved. Configuration freshness permits the upstream default 300s interval.

References: RFC 3621, CISCO-PROCESS-MIB, upstream SE109P exporter protocol documentation.
