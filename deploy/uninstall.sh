#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Run as root"; exit 1; }
systemctl disable --now netmon.service || true
rm -f /etc/systemd/system/netmon.service /usr/local/bin/netmon
systemctl daemon-reload
echo "Configuration, secrets and service account retained."
