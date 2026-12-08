# Operational context

The eighth read-only MCP tool, `operational_context`, provides bounded evidence across infrastructure, DNS and IDS adapters. It is intended for agent triage and situational awareness, not automated incident decisions. An optional device ID restricts groups; active alarms retain global scope. The tool uses existing snapshots and Netdata alarms, creates no background jobs and stores no new history.

Each group includes collection timestamp, age, health, freshness and an explicit metric allowlist. Unknown groups, stale observations and unhealthy groups do not contribute metric values. A group is capped at 128 selected gauges and marks truncation. Missing alarm data is null, not an empty successful result. Existing tools remain available for detailed inspection and history.

This is a context bundle, not an incident detector. Simultaneous measurements do not establish causality. DNS rolling-window averages and sensor interval rates have different time semantics. Do not join DNS client names to device IDs without separately validated identity data. No raw DNS rankings, signature events, packet payloads, risk scores, notifications or incident persistence are added. Consumers own attribution, deduplication and response policy.

## Historical evidence

Pass optional `charts` (1–4 unique exact IDs from `list_charts`), `seconds` (60–86400, default 900) and `points` (2–120, default 60) to `operational_context`. The tool requests average history over a shared absolute Unix time window using Netdata `options=unaligned`. Netdata aligns grouped samples to wall-clock boundaries by default; disabling alignment prevents bucket timestamps from shifting outside the requested window. The `after` boundary is exclusive and `before` is inclusive. Returned timestamps may differ between charts; consumers must compare actual timestamps, not row indexes. Null values are retained; no interpolation, zero filling or statistical correlation is performed. A failed chart is marked unavailable independently, with completeness false. Empty successful history is distinct from failed retrieval. Each history request has a three-second socket timeout; this is not a hard overall deadline. Requests execute serially on demand. A device filter applies to snapshot groups only, not explicitly requested charts or global active alarms.

Example arguments: `{"charts":["<chart ID from list_charts>"],"seconds":900,"points":30}`.

## Freshness policy and retrieval completeness

The collector snapshot supplies `GroupIntervalsSeconds` from the adapter's declared group intervals. Operational context uses a limit of twice the interval plus 45 seconds, matching the collector readiness age budget, with a five-second future-clock tolerance. It returns `collection_interval_seconds`, `freshness_limit_seconds`, `freshness_policy` and `freshness_reason`. Older collectors without interval metadata use conservative legacy defaults; unknown groups fail closed. Invalid or missing group metadata in a new collector is unmapped. Healthy collection does not imply fresh evidence. Only fresh allowlisted gauges contribute current metrics.

`complete` and `retrieval_complete` both indicate successful retrieval and validation of every requested chart, not sample coverage. Each successful chart reports row_count, populated_rows (at least one numeric value), null_rows (all dimensions null), partial_rows (mixed numeric and null values), and populated_row_ratio (fraction of returned rows populated; null for empty history). Missing timestamps are not synthesized. Failed charts report null counts and a bounded error_reason without upstream bodies. Ratios are not estimates of expected sampling coverage. Netdata aggregation occurs upstream; MCP does not interpolate or fill data.
