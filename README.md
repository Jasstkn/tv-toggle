# TV Toggle

Turn a Google TV or Android TV on and off from your iPhone or with Siri. A Raspberry Pi pairs with the TV once, then handles authenticated requests from Apple Shortcuts.

[![Install TV Toggle from iCloud](https://img.shields.io/badge/Apple_Shortcuts-Install_TV_Toggle-1463DC?style=for-the-badge&logo=apple&logoColor=white)](https://www.icloud.com/shortcuts/3c623dc32cc34e6aafaebd8767a16772)

[Set up the Pi](#1-install-and-pair) · [Download the signed shortcut](assets/TV%20Toggle.shortcut?raw=true)

Tested with a Thomson 4K TV running Android TV 14 and a Raspberry Pi running 64-bit Linux. The TV needs Android TV Remote Service v2. Standby behavior varies by model. No ADB or developer mode is required.

## 1. Install and pair

Use a regular account on Raspberry Pi OS with systemd, sudo, OpenSSL, and Go 1.26 or newer. Connect the Pi and TV to the same trusted LAN. Reserve the TV's IPv4 address in DHCP. Turn the TV on.

From the repository directory, run the installer with your TV’s IPv4 address.

```sh
./install.sh 192.168.1.100
```

Enter the six-character hexadecimal code shown on the TV. The installer uses the [gtvkeys pairing flow](https://github.com/gungstarbeiter/gtvkeys/blob/0eba2c0bea3bf49379a6b485ec39a8565f249454/README.md#quick-start) over TCP 6467. Subsequent commands use the saved certificate and key over TCP 6466. The installer also generates a private token and starts a systemd service on `127.0.0.1:8082`.

Test a single press from the Pi and allow a few seconds for the screen to respond.

```sh
tv-toggle toggle 192.168.1.100
```

If the TV wakes immediately after turning off but fails after a longer wait, configure [Wake-on-LAN](#wake-on-lan).

## 2. Connect the iPhone

This example uses Tailscale on the Pi and iPhone. Connect both to the same tailnet. Check existing routes before selecting a free HTTPS port.

```sh
sudo tailscale serve status
sudo tailscale serve --bg --https=8444 http://127.0.0.1:8082
```

Use the HTTPS address printed by Serve, including the port, and append `/tv/toggle`. For example, `https://my-pi.example.ts.net:8444/tv/toggle`. Run the following command on the Pi in a private terminal to display your token.

```sh
sudo sed -n 's/^TV_TOKEN=//p' /etc/tv-toggle/server.env
```

**Keep the endpoint private.** Anyone who can reach the endpoint and has the token can control the TV. Restrict access to trusted tailnet devices. The Pi does not verify the TV’s TLS certificate, so pair and operate the TV only on a trusted LAN.

## 3. Install the iPhone shortcut

1. On your iPhone, open [TV Toggle on iCloud](https://www.icloud.com/shortcuts/3c623dc32cc34e6aafaebd8767a16772) and tap **Get Shortcut**.
2. Follow the setup prompts. Enter your complete HTTPS URL ending in `/tv/toggle`, then the token alone without `Bearer`.
3. Add the shortcut, run it once and allow the connection to the Pi. Try “Hey Siri, TV Toggle.”

If iCloud is unavailable, [download the signed shortcut](assets/TV%20Toggle.shortcut?raw=true) in Safari and open it in Files. Keep your configured shortcut private. It contains your access token.

## Wake-on-LAN

Some TVs stop answering remote requests in deep standby. Enable network standby or Wake-on-LAN on the TV if supported. Use `sudoedit /etc/tv-toggle/server.env` to add the TV adapter's MAC address and your LAN broadcast address. Replace both examples and leave the existing settings intact.

```ini
TV_MAC=02:00:00:00:00:01
TV_BROADCAST=192.168.1.255
```

Run `sudo systemctl restart tv-toggle`. After a handshake timeout, `toggle` and `on` send a wake packet, wait four seconds, reconnect and send the key. Allow about ten seconds before checking the screen. The `off` command never sends a wake packet. For direct CLI tests, export these variables in the shell as well.

## HTTP and CLI reference

Send an empty POST with the header `Authorization: Bearer YOUR_TOKEN`. Replace the IP in the CLI examples with the TV address.

| Endpoint | Local command | Behavior |
| --- | --- | --- |
| `/tv/toggle` | `tv-toggle toggle 192.168.1.100` | Press Power once. Recommended for Thomson. |
| `/tv/on` | `tv-toggle on 192.168.1.100` | Send the Android wake key. Some TVs ignore it. |
| `/tv/off` | `tv-toggle off 192.168.1.100` | Press Power only if the remote reports the TV is on. |

A 204 response means the command completed without a reported error. Check the screen before retrying a toggle. A second press can reverse the first.

| Status | What to check |
| --- | --- |
| 401 | Verify the token and Authorization header. |
| 409 | Wait for the previous command to finish. |
| 502 | Check the TV address, pairing, and standby settings. |

```sh
systemctl status tv-toggle
journalctl -u tv-toggle -n 50
```

## Maintenance

- Run the installer again to update or change the TV IP. It preserves the token and wake settings. To use a prebuilt binary, supply its path as the second argument.
- The CLI reads `cert.pem` and `key.pem` from `$XDG_CONFIG_HOME/tv-toggle` or `~/.config/tv-toggle`. Keep both private. To reuse an existing gtvkeys pairing, place both files there before installing.
- If the TV forgets the Pi, run `tv-toggle pair 192.168.1.100` as the installing user and rerun the installer to refresh the service copies.
- The systemd unit reads `TV_IP` and `TV_TOKEN` from `/etc/tv-toggle/server.env` and supplies both PEM files via `CREDENTIALS_DIRECTORY`. To start the server manually, use `tv-toggle serve 192.168.1.100` with a random `TV_TOKEN` of at least 32 characters.

## Project policy

TV Toggle is maintained by its author. The repository is available for installation and reference. It does not accept external contributions, pull requests, or support requests.

## Development

The Go module pins [gtvkeys](https://github.com/gungstarbeiter/gtvkeys) using a replacement because upstream declares the module path `gtvkeys`. Unit tests run without a TV.

Install the development tools with Go and put the Go binary directory on your PATH.

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
go install github.com/umputun/spot/cmd/spot@v1.22.0
```

Copy `.env.example` to `.env` if you do not already have one. Use plain
`KEY=value` entries. The example builds for Linux ARM64. Omit both target
settings for a native build. For a paired local machine, set `TV_IP` and
`TV_TOKEN` to use `make run`.

```sh
make check  # Check formatting, lint, run race tests and scan the target for vulnerabilities
make build  # Write build/<os>-<arch>/tv-toggle
```

Use `make fmt` to format Go files. To build for an x86-64 Linux host, run
`make build TARGET_OS=linux TARGET_ARCH=amd64`.

### Copy a build to an existing installation

Use the installer above for first-time pairing. For updates, set `PI_HOST`
and `PI_USER` in `.env` and select the same target used for the build.
Spot uses the SSH agent and checks the host key against `~/.ssh/known_hosts`.
The remote account needs a home under `/home` and non-interactive sudo for
the replacement in `/usr/local/bin`.

```sh
make plan    # Preview locally without contacting the host
make deploy  # Copy the existing Linux ARM64 or AMD64 binary
```

The upload checks the host architecture, skips identical files and replaces
the executable atomically. Pairing files and server settings stay in place.
Run `sudo systemctl restart tv-toggle` on the host when ready to activate
the new binary.
