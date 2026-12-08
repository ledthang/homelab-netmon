# Operational context (development)

The read-only MCP tool `operational_context` provides bounded evidence across infrastructure, DNS and IDS adapters. An optional device ID restricts groups; active alarms retain global scope. The tool uses existing snapshots and Netdata alarms, creates no background jobs and stores no new history.

Each group includes collection timestamp, age, health, freshness and an explicit metric allowlist. Unknown groups, stale observations and unhealthy groups do not contribute metric values. A group is capped at 128 selected gauges and marks truncation. Missing alarm data is null, not an empty successful result. Existing tools remain available for detailed inspection and history.

This is a context bundle, not an incident detector. Simultaneous measurements do not establish causality. DNS rolling-window averages and sensor interval rates have different time semantics. Do not join DNS client names to device IDs without separately validated identity data. No raw DNS rankings, signature events, packet payloads, risk scores, notifications or incident persistence are added. Consumers own attribution, deduplication and response policy.
