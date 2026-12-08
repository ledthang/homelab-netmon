# Cisco optional enrichment

Set `"CiscoEnrichment": true` on a Cisco device in the Netmon JSON configuration. Default false preserves existing device behavior. Each optional group polls every 120 seconds with an 8-second context deadline. Failed groups still report group_up=0 but do not gate core /healthz readiness. Unsupported OIDs are not zero-valued measurements. Live compatibility must be checked per model/firmware.

| Group | MIB | Root |
|---|---|---|
| memory | CISCO-MEMORY-POOL-MIB | .1.3.6.1.4.1.9.9.48.1.1.1 |
| temperature | CISCO-ENVMON-MIB | .1.3.6.1.4.1.9.9.13.1.3.1 |
| poe_ports | POWER-ETHERNET-MIB | .1.3.6.1.2.1.105.1.1.1 |
| poe_port_power | CISCO-POWER-ETHERNET-EXT-MIB | .1.3.6.1.4.1.9.9.402.1.2.1 |

Memory pools are separate, not summed into device RAM. Temperature uses legacy unsigned Celsius and sensor state, not a guessed ENTITY-SENSOR scale. PSE group/port indices are not IF-MIB ifIndex; no inferred port mapping. Allocated and consumed power are separate measurements, converted from milliwatts to watts. Per-port support is hardware-dependent. Update the Netdata job selector and profile together.

Sources: [Cisco MIB repository](https://github.com/cisco/cisco-mibs), [RFC 3621](https://datatracker.ietf.org/doc/html/rfc3621).
