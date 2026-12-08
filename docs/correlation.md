# Operational context

The eighth read-only MCP tool, `operational_context`, provides bounded evidence across infrastructure, DNS and IDS adapters. It is intended for agent triage and situational awareness, not automated incident decisions. An optional device ID restricts groups; active alarms retain global scope. The tool uses existing snapshots and Netdata alarms, creates no background jobs and stores no new history.

Each group includes collection timestamp, age, health, freshness and an explicit metric allowlist. Unknown groups, stale observations and unhealthy groups do not contribute metric values. A group is capped at 128 selected gauges and marks truncation. Missing alarm data is null, not an empty successful result. Existing tools remain available for detailed inspection and history.

This is a context bundle, not an incident detector. Simultaneous measurements do not establish causality. DNS rolling-window averages and sensor interval rates have different time semantics. Do not join DNS client names to device IDs without separately validated identity data. No raw DNS rankings, signature events, packet payloads, risk scores, notifications or incident persistence are added. Consumers own attribution, deduplication and response policy.

## Historical evidence

Pass optional `charts` (1–4 unique exact IDs from `list_charts`), `seconds` (60–86400, default 900) and `points` (2–120, default 60) to `operational_context`. The tool requests average history over a shared absolute Unix time window using Netdata `options=unaligned`. Netdata aligns grouped samples to wall-clock boundaries by default; disabling alignment prevents bucket timestamps from shifting outside the requested window. The `after` boundary is exclusive and `before` is inclusive. Returned timestamps may differ between charts; consumers must compare actual timestamps, not row indexes. Null values are retained; no interpolation, zero filling or statistical correlation is performed. A failed chart is marked unavailable independently, with completeness false. Empty successful history is distinct from failed retrieval. Each history request has a three-second socket timeout; this is not a hard overall deadline. Requests execute serially on demand. A device filter applies to snapshot groups only, not explicitly requested charts or global active alarms.

Example arguments: `{"charts":["<chart ID from list_charts>"],"seconds":900,"points":30}`.
