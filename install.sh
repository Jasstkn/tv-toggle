#!/bin/sh
set -eu
cd "$(dirname "$0")"
ip=${1:?Usage: ./install.sh TV_IPV4 [prebuilt-binary]}
# Only a validated IPv4 address may enter the systemd environment file.
printf '%s\n' "$ip" | awk -F. 'NF != 4 {exit 1} {for(i=1;i<=4;i++) if ($i !~ /^(0|[1-9][0-9]?[0-9]?)$/ || $i>255) exit 1} END {if(NR!=1) exit 1}'
umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
bin=${2:-}
if [ -z "$bin" ]; then
    bin=$tmp/tv-toggle
    go build -o "$bin" .
fi
config=${XDG_CONFIG_HOME:-$HOME/.config}/tv-toggle
if [ ! -f "$config/cert.pem" ] || [ ! -f "$config/key.pem" ]; then
    "$bin" pair "$ip"
fi
dest=/etc/tv-toggle
sudo install -d -m 700 "$dest"
sudo install -m 600 "$config/cert.pem" "$config/key.pem" "$dest/"
if sudo test -f "$dest/server.env"; then
    sudo grep -E '^(TV_TOKEN|TV_MAC|TV_BROADCAST)=' "$dest/server.env" > "$tmp/server.env"
else
    token=$(openssl rand -hex 32)
    printf 'TV_TOKEN=%s\n' "$token" > "$tmp/server.env"
fi
printf 'TV_IP=%s\n' "$ip" >> "$tmp/server.env"
sudo install -m 600 "$tmp/server.env" "$dest/"
sudo install -m 755 "$bin" /usr/local/bin/tv-toggle
sudo install -m 644 tv-toggle.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable tv-toggle
sudo systemctl restart tv-toggle
sudo systemctl is-active tv-toggle
