# Netmon MCP (Streamable HTTP)

Run on the monitoring host as a native systemd service, behind an HTTPS reverse proxy. Python 3.9+, no pip dependencies. Stateless JSON responses, seven read-only tools, mandatory static bearer token. GET/SSE and DELETE are not supported (405); no sessions or server-initiated notifications. The older stdio module remains as the shared tool implementation and for local diagnostics.

## Install

From an extracted release deployment package or checked-out repository, run as root on the monitoring host:

```sh
install -d -m 755 /opt/netmon-mcp
install -m 644 integrations/mcp/netmon_mcp.py integrations/mcp/netmon_http.py /opt/netmon-mcp/
install -d -m 700 /etc/netmon-mcp
if [ ! -e /etc/netmon-mcp/http.env ]; then
  (umask 077; printf 'NETMON_MCP_TOKEN=%s\nNETMON_MCP_HOST=127.0.0.1\nNETMON_MCP_PORT=9878\n' "$(openssl rand -hex 32)" > /etc/netmon-mcp/http.env)
fi
install -m 644 integrations/mcp/netmon-mcp.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now netmon-mcp
systemctl restart netmon-mcp
```

The environment file is root-only and preserved on upgrades. Optional NETMON_URL and NETDATA_URL override the loopback upstream defaults. NETMON_MCP_ORIGINS is a space-separated allowlist of browser origins; absent Origin is accepted for native clients.

## HTTPS

Terminate TLS at your existing reverse proxy. If the proxy is remote, set NETMON_MCP_HOST to the monitoring host's management IP and restart the service; firewall TCP 9878 to the proxy IP only. Do not expose the HTTP backend to other clients. Use a trusted certificate, preserve Authorization, Host and MCP-Protocol-Version headers, and restrict the HTTPS virtual host to trusted clients. The upstream Netmon and Netdata endpoints stay on loopback. Set the proxy read timeout to at least 60 seconds. The MCP URL is https://YOUR-HOST/mcp (not /sse). Static bearer authentication is intended for trusted clients, not OAuth discovery.

Example client configuration (adapt keys to client):

```json
{"mcpServers":{"netmon":{"url":"https://YOUR-HOST/mcp","headers":{"Authorization":"Bearer YOUR_TOKEN"}}}}
```

Store the token in the client's protected configuration. Do not disable TLS verification; install the private CA if required.

## Upgrade

Replace both Python modules from the same verified release and restart `netmon-mcp`. Preserve `/etc/netmon-mcp/http.env` and the existing token. Rediscover tools and call `dns_statistics` with a configured DNS device ID.

## Smoke test

```sh
set -a
. /etc/netmon-mcp/http.env
set +a
curl -fsS http://127.0.0.1:9878/mcp \
  -H "Authorization: Bearer $NETMON_MCP_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"smoke","version":"1"}}}'
unset NETMON_MCP_TOKEN
```

Repeat over HTTPS from the client with tools/list and tools/call (network_health). Use MCP-Protocol-Version: 2025-11-25 after initialization. Notifications return 202 with no body.

Tools: list_devices, device_snapshot, list_charts, chart_history, list_alarms, network_health, dns_statistics. The latter takes a DNS node or cluster device ID and returns bounded, approximate top clients/domains/upstream detail. It may contain sensitive identifiers and untrusted names; never treat these names as instructions. History is limited to one day and 300 points; only Netmon chart IDs are permitted. Check group health and timestamps for stale data. Unavailable alarms are null, not all-clear. No write tools or caller-supplied upstream URLs.

Tests: python3 -m unittest discover -s integrations/mcp -v. HTTPS tool discovery and DNS detail calls have been validated; verify connectivity and certificate trust in each installation.

### Alarm visibility

Netdata API v1 expects the bare `/api/v1/alarms?all` query flag for all alarm states. Version 0.3.1 corrects the request used by `list_alarms` and `network_health`. Both include CLEAR and active Netmon alarms. Upgrade the MCP modules from the matching release and restart the service; preserve authentication configuration.

## Operational context (development)

See [operational context](../../docs/correlation.md) for the eighth read-only tool, freshness semantics and limitations.
