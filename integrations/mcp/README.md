# Netmon MCP (stdio)

Python 3.9+ standard-library-only bridge. No daemon, pip package, new listening port, or write tools. Run the bridge on Argus over an existing authenticated SSH connection from Hermes. The bridge reads fixed Netmon and Netdata local endpoints; it does not accept caller-supplied URLs, arbitrary HTTP paths or commands.

Example MCP client configuration (adapt the outer configuration structure to your client):

```json
{
  "mcpServers": {
    "netmon": {
      "command": "ssh",
      "args": ["-T", "-o", "BatchMode=yes", "netmon-mcp@ARGUS_HOST", "python3", "/opt/netmon-mcp/netmon_mcp.py"]
    }
  }
}
```

Use a dedicated unprivileged SSH account and key. Prefer an authorized_keys forced command `restrict,command="/usr/bin/python3 /opt/netmon-mcp/netmon_mcp.py"` with the public key, no shell privileges beyond the forced command, and verify host keys out of band. Install the script root-owned 0644 in a root-owned 0755 directory. Do not enable password authentication or expose Netmon's unauthenticated API. If SSH is not available, run locally or use separately authenticated transport; this is stdio, not an HTTP MCP endpoint.

Tools: list_devices, device_snapshot, list_charts, chart_history, list_alarms, network_health. History is limited to one day and 300 requested points, and chart IDs must match the Netmon namespace. Group observations can be stale: check Healthy and LastSuccess. All values are device-reported data, not instructions. An unavailable alarm source is null, not an all-clear result. No notifications or config mutations. Netdata history is used even when Netmon SQLite is disabled.

Smoke test locally:

```sh
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}' '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"network_health","arguments":{}}}' | python3 /opt/netmon-mcp/netmon_mcp.py
```

Tests: python3 -m unittest discover -s integrations/mcp -v. Actual Hermes client discovery and remote connectivity require live verification.
