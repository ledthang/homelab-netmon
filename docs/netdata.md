# Netdata integration

Netmon owns collection, normalization and rate derivation. Netdata is an optional consumer of the read-only Prometheus text endpoint at /metrics. No Prometheus server is required. Netdata's generic go.d prometheus collector can scrape this endpoint.

For an Agent on the same host, merge deploy/netdata/prometheus.conf.example into /etc/netdata/go.d/prometheus.conf (preserve existing jobs) and restart Netdata. For an Agent on another host, use an authenticated or access-controlled private transport; do not expose Netmon's unauthenticated API to untrusted networks.

Set DisableHistory to true in Netmon's runtime JSON if Netdata is the sole history store. Do not delete existing history automatically. Restart Netmon after editing configuration.

Metrics carry device, adapter and group labels, plus normalized metric labels where applicable. Only healthy, fresh group gauges are exported. Failed groups still expose netmon_group_up=0, but their old telemetry is omitted. Rates are already bits per second; do not differentiate these gauges again. Netmon JSON retains raw counters and last successful observations.

Generic Netdata charts are the initial integration. Vendor-specific chart profiles, alert rules and separate remote-node identity are not implemented yet. Validate chart cardinality, missing-data behavior and resource use on the installed Agent version.

Reference: https://learn.netdata.cloud/docs/collecting-metrics/collectors/applications/prometheus-endpoint
