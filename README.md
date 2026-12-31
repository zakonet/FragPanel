# FragPanel

A lightweight web panel for managing Counter-Strike 2 dedicated servers.
One Go binary with the frontend embedded — no database, no Docker required.

## One-line install (Linux)

```sh
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh
```

The installer installs 32-bit libraries where needed, downloads the matching
release, creates the `fragpanel` system user, configures and starts a systemd
service, and generates an initial admin password on first install. Options go
through the environment, for example
`curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_PORT=9090 sh`:
`FRAGPANEL_VERSION=vX.Y.Z` chooses a release, `FRAGPANEL_PORT` changes the
panel port (default `8080`), and `FRAGPANEL_OPEN_FIREWALL=1` adds detected
firewall rules automatically (by default the installer only prints the ports
to open).

## Features

- Administrator login (single admin, bcrypt-hashed password)
- Multiple server instances: start, stop, restart
- One-click SteamCMD download and CS2 install / update (app 730)
  with live output
- Quick-create wizard: generates `server.cfg`, launch arguments and
  walks through GSLT setup
- RCON console
- Live log streaming (SSE)
- Config file editing (`server.cfg` and friends)
- Player count and current map via RCON `status`
- Plugin management: one-click MetaMod and CounterStrikeSharp install,
  plugin upload, enable / disable / delete
- Admin settings page: panel name, session lifetime, password change

## Quick start

```sh
FRAGPANEL_PASSWORD='change-me' ./fragpanel
# open http://localhost:8080
```

Environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `FRAGPANEL_ADDR` | `:8080` | Listen address |
| `FRAGPANEL_PASSWORD` | *(generated, printed once)* | Initial admin password |
| `FRAGPANEL_DATA` | `./data` | Data directory (instances, password hash) |

SteamCMD can be installed from the panel. On Linux it is a 32-bit binary,
so the host needs 32-bit libraries — Debian/Ubuntu:
`sudo apt install -y lib32gcc-s1 lib32stdc++6`. The panel detects this and
shows the exact command when they are missing. You also need a Game Server
Login Token (GSLT) for your server to show up in the server browser.

## Deployment

### Release binaries

Download the archives and `checksums.txt` from the [GitHub Releases page](https://github.com/zakonet/FragPanel/releases). Keep the downloaded files together and verify them with:

```sh
sha256sum -c checksums.txt
```

Extract the archive for your operating system and architecture, then start `fragpanel` (or `fragpanel.exe` on Windows). Set `FRAGPANEL_ADDR`, `FRAGPANEL_PASSWORD`, and `FRAGPANEL_DATA` as needed. If `FRAGPANEL_PASSWORD` is unset, FragPanel generates the initial admin password and prints it once at startup.

### Docker

Build and run the image with a named volume for persistent instance data:

```sh
docker build -t fragpanel .
docker run -d --name fragpanel \
  -p 8080:8080 \
  -v fragpanel-data:/data \
  -e FRAGPANEL_PASSWORD \
  fragpanel
```

Set `FRAGPANEL_PASSWORD` in the environment before running the container, or leave it unset and read the generated initial password from `docker logs fragpanel`. The panel container does not remove SteamCMD or CS2 host requirements. Check Valve's current CS2 dedicated server requirements when choosing a host, and publish the game server's required UDP ports separately from the panel's port 8080.

### systemd

On a Linux host, create the service account, install a Linux release binary, and copy the unit:

```sh
sudo useradd --system --home-dir /var/lib/fragpanel --no-create-home --shell /usr/sbin/nologin fragpanel
sudo install -o root -g root -m 0755 fragpanel /usr/local/bin/fragpanel
sudo install -d -m 0755 /etc/fragpanel
sudo install -o root -g root -m 0644 deploy/fragpanel.service /etc/systemd/system/fragpanel.service
```

Optionally set `FRAGPANEL_PASSWORD` in `/etc/fragpanel/fragpanel.env` with `sudoedit /etc/fragpanel/fragpanel.env`. Then enable and start the service:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now fragpanel
sudo journalctl -u fragpanel -n 100 --no-pager
```

If no initial password was configured, find the generated password in the startup journal and save it. The unit stores instance data under `/var/lib/fragpanel`.

## Development

```sh
# backend
go run ./cmd/fragpanel

# frontend (separate terminal, proxies /api to :8080)
cd web && npm install && npm run dev

# production build (frontend embedded into the binary)
cd web && npm run build && cd ..
go build -o fragpanel ./cmd/fragpanel
```

The API contract lives in [docs/api.md](docs/api.md).

## License

Apache-2.0
