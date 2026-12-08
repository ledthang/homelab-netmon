# Netdata integration

Netmon owns collection, normalization and rate derivation. Netdata is an optional consumer of the read-only Prometheus text endpoint at /metrics. No Prometheus server is required. Netdata's generic go.d prometheus collector can scrape this endpoint.

For an Agent on the same host, merge deploy/netdata/prometheus.conf.example into /etc/netdata/go.d/prometheus.conf (preserve existing jobs) and restart Netdata. For an Agent on another host, use an authenticated or access-controlled private transport; do not expose Netmon's unauthenticated API to untrusted networks.

Set DisableHistory to true in Netmon's runtime JSON if Netdata is the sole history store. Do not delete existing history automatically. Restart Netmon after editing configuration.

Metrics carry device, adapter and group labels, plus normalized metric labels where applicable. Only healthy, fresh group gauges are exported. Failed groups still expose netmon_group_up=0, but their old telemetry is omitted. Bandwidth rates are already bits per second; packet rates are packets per second. Do not differentiate these gauges again. Netmon JSON retains raw counters and last successful observations.

The custom Netmon profile and optional lightweight configuration are provided in [deploy/netdata](../deploy/netdata/README.md). The expanded profile includes validated packet-rate and radio noise-floor charts. Optional alert templates are included; separate remote-node identity is not implemented. Validate chart cardinality, missing-data behavior and resource use on the installed Agent version.

Reference: https://learn.netdata.cloud/docs/collecting-metrics/collectors/applications/prometheus-endpoint

## First integration check

The example job selects operational metrics only, avoiding raw packet gauges and VLAN membership cardinality. All exported metric families have explicit gauge types. Generic chart rendering is version dependent; check the Agent before using advanced chart profiles. Do not enable both a generic scrape job and another Netmon plugin for the same metrics.

From the Agent host, check:

```sh
curl -fsS http://127.0.0.1:9877/healthz
curl -fsS http://127.0.0.1:9877/metrics | grep '^netmon_group_up'
netdata -v
curl -fsS http://127.0.0.1:19999/api/v1/charts | jq '[.charts | to_entries[] | select(.key | contains("netmon")) | {id:.key,context:.value.context,units:.value.units}]'
```

Allow at least two successful interface collection cycles before checking derived traffic rates. Missing or failed samples are not zero. Generic collector dimensions and chart grouping should be confirmed on the installed version before authoring alarms or profiles. No Agent installation is performed by Netmon.

## DNS monitoring (v0.2.0)

Merge the new DNS selectors and update the profile together. DNS totals and average QPS describe the configured statistics window; do not sum logical cluster and member series or differentiate rolling totals. The optional `netmon_dns_cluster_degraded` template evaluates sustained incomplete coverage. A CLEAR state confirms registration, not live failure/recovery delivery. See [DNS semantics](adguardhome.md).

## Suricata monitoring

Merge Suricata selectors and install the matching profile. Rates are already normalized gauges; do not differentiate them again. Worker and aggregate charts overlap and must not be summed. Optional alarms cover capture loss, rules failed and queue overflow. Tune thresholds to the local workload. See [Suricata](suricata.md).
