# Netdata dashboard

The Netmon profile targets Netdata v2.13.0. The bandwidth chart structure and dedicated lightweight Agent configuration were validated on a live Linux deployment. The expanded profile was live validated on one deployment, including SNMP and SE109P packet charts and Aruba noise floor.

Install only the custom profile into an existing Agent:

```sh
sudo install -d -m 0755 /etc/netdata/go.d/prometheus.profiles
sudo install -m 0644 profiles/netmon.yaml /etc/netdata/go.d/prometheus.profiles/netmon.yaml
sudo systemctl restart netdata
```

The above assumes the working directory is deploy/netdata and an existing Netmon Prometheus job. Merge prometheus.conf.example into existing jobs if necessary. Auto profile selection is sufficient. Do not overwrite existing jobs. Review the Netdata journal and /api/v1/charts after restart.

The profile covers bandwidth, status, capacity, CPU, storage, power and collection health. It preserves the per-interface identity; traffic across bridges, VLANs and physical interfaces must not be summed as a device total. PSE groups remain distinct. State metrics use source enum values (IF-MIB admin/oper status, vendor PoE status, and 0/1 health); they are not boolean conversions. Missing measurements must not be treated as zero. Uncovered metric families retain generic charts.

## Optional dedicated lightweight Agent

The *.lightweight files are opt-in examples for a dedicated network dashboard, not general-purpose defaults. They disable host collectors and other go.d modules. Back up existing configuration, inspect and merge changes manually; do not overwrite other workloads' monitoring. The sd examples disable local-listener and Docker discovery to prevent duplicate collection. Their exact paths are /etc/netdata/go.d/sd/net_listeners.conf and /etc/netdata/go.d/sd/docker.conf.

The web listener is loopback by default. Use an authenticated reverse proxy or a restricted management listener with firewall ACLs if remote access is needed. Retention size is a DB-engine target rather than a total-directory quota. Keep SQLite enabled until Netdata historical collection is verified, then optionally set DisableHistory=true in Netmon without deleting existing history.

## References

- https://github.com/netdata/netdata/blob/v2.13.0/src/go/plugin/go.d/collector/prometheus/profile-format.md
- https://github.com/netdata/netdata/blob/v2.13.0/src/go/plugin/framework/charttpl/README.md

No host inventory, production metric snapshots or credentials are included.

## Interface quality

Utilization is calculated independently for RX and TX using the link capacity reported by the same successful snapshot. It is omitted for down links, unknown capacity and invalid rates; logical interfaces may have nominal rather than physical capacity. Error/discard rates use IF-MIB counters, suppress resets and ambiguous Counter32 intervals, and are not mapped to SE109P vendor failed/CRC counters; those have their own charts. Missing samples are not zero. Update both the profile and job selector when upgrading.

## Optional alarms

Install health.d/netmon.conf to /etc/netdata/health.d/netmon.conf after updating the job selector and chart profile. Restart the Agent and inspect /api/v1/alarms?all. Device readiness alerts exclude optional failures; interface utilization alerts are separate RX and TX sustained averages with hysteresis. Logical interfaces may have nominal capacity; tune or disable inappropriate alerts. These are opt-in templates; availability/utilization evaluation and a Cisco thermal WARNING were observed on one live deployment. Discord delivery was reported working; recovery transitions require separate verification. Notifications and recovery delivery are managed by Netdata, not by Netmon; configure recipients and test them separately. No Discord credentials are included. Missing data is not treated as zero. A complete exporter outage also needs Agent/job availability monitoring; device readiness alone cannot detect a vanished series.

### Troubleshooting: charts exist but custom alarms are missing

Check the complete directory path and test readability as the Netdata service account:

```sh
namei -l /etc/netdata/health.d/netmon.conf
runuser -u netdata -- test -r /etc/netdata/health.d/netmon.conf
```

On a native installation where /etc/netdata is root:root mode 0700, the daemon cannot traverse the directory after dropping privileges. If the service account is netdata and the configuration directory is dedicated to Netdata, review its contents for sensitive files, then grant the service group access with `chgrp netdata /etc/netdata` and `chmod 750 /etc/netdata`. Do not apply recursive permission changes. Ensure health.d is traversable and the alarm file readable. Reload with `netdatacli reload-health`, then inspect `/api/v1/alarms?all` after evaluation. A CLEAR status validates registration/evaluation, not notification delivery or failure/recovery transitions.

## Packet rate coverage

SNMP interfaces expose separate RX/TX unicast, multicast and broadcast packets/s when supported. HC counters are preferred; legacy Counter32 rates are conservative and unavailable when wrap/reset ambiguity cannot be excluded. SE109P also exposes best-effort packet rates from raw samples with separate basic/detail timestamps, observed link epoch and uptime guards. Counter width is unknown; decreases are suppressed, not corrected for wrap. Unreported resets and undetected wraps remain possible. Basic and detailed categories are not summed. No total packet rate is fabricated from incomplete categories.

## Discord delivery and recovery acceptance

Use native Netdata Agent notifications; no additional webhook sender is needed. Edit /etc/netdata/health_alarm_notify.conf with the local edit-config utility. Merge these settings with existing notification configuration:

```sh
SEND_DISCORD="YES"
DISCORD_WEBHOOK_URL="https://discord.com/api/webhooks/REPLACE/LOCALLY"
DEFAULT_RECIPIENT_DISCORD="alerts"
role_recipients_discord[sysadmin]="alerts"
```

Keep the real webhook out of Git and shell history; restrict the file to root and the Netdata service group (0640). Verify Netdata can read it. Only run the following when test messages are desired; it exercises all configured notification mechanisms for sysadmin:

```sh
runuser -u netdata -- /usr/libexec/netdata/plugins.d/alarm-notify.sh test sysadmin
```

Confirm warning, critical and clear/recovery messages in Discord. This tests delivery, not actual threshold transitions; validate those separately with a controlled test chart or a naturally recovering alarm. Never disconnect production network devices for testing. See https://learn.netdata.cloud/docs/alerts-and-notifications/notifications/agent-dispatched-notifications/discord (or the Discord integration in Netdata documentation).

## DNS upgrade (v0.2.0)

Merge DNS selectors into the existing Netmon job, update the custom profile and review the optional health template before installing it. Preserve unrelated jobs and local alarm customization. The cluster degraded alarm uses sustained incomplete coverage; a CLEAR registration was live observed, but warning and recovery delivery were not exercised. DNS average QPS is a window average, not an instantaneous rate. See [AdGuard Home configuration](../../docs/adguardhome.md).
