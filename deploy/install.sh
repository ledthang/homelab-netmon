#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Run as root"; exit 1; }
[[ $# == 1 && -f "$1" ]] || { echo "Usage: bash deploy/install.sh /path/to/verified-binary"; exit 1; }
base=$(cd -- "$(dirname -- "$0")" && pwd)
getent group netmon >/dev/null || groupadd --system netmon
id netmon >/dev/null 2>&1 || useradd --system --gid netmon --no-create-home --shell /usr/sbin/nologin netmon
install -d -m 0750 -o root -g netmon /etc/netmon
if [[ ! -e /etc/netmon/config.json ]]; then
 install -m 0640 -o root -g netmon "$base/config.example.json" /etc/netmon/config.json
fi
install -m 0755 "$1" /usr/local/bin/netmon.new
mv -f /usr/local/bin/netmon.new /usr/local/bin/netmon
install -m 0644 "$base/netmon.service" /etc/systemd/system/netmon.service
systemctl daemon-reload
echo "Configure /etc/netmon/config.json and community files before starting netmon."
