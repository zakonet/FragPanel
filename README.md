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

- Multi-user login with role-based access (`admin` / `operator` /
  `viewer`, bcrypt-hashed passwords) — see [Users and roles](#users-and-roles)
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
- Admin settings page: panel name and session lifetime; every user can
  change their own password

## Quick start

```sh
FRAGPANEL_PASSWORD='change-me' ./fragpanel
# open http://localhost:8080 and sign in as `admin`
```

Environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `FRAGPANEL_ADDR` | `:8080` | Listen address |
| `FRAGPANEL_PASSWORD` | *(generated, printed once)* | Seeds the initial `admin` password on first run only |
| `FRAGPANEL_DATA` | `./data` | Data directory (instances, users, settings, managed SteamCMD) |

You do not need to install SteamCMD on the host beforehand: an admin can
download the official SteamCMD package from the panel (into
`<data>/steamcmd`), and instances with the default `steamcmdPath` use that
managed copy for CS2 install / update. A custom `steamcmdPath` still works
if you prefer your own SteamCMD installation.

On Linux (amd64) SteamCMD is a 32-bit binary, so the host needs the 32-bit
dynamic loader (`/lib/ld-linux.so.2`) and libraries. The panel checks for
the loader, shows the exact install command for Debian/Ubuntu, Fedora/RHEL,
or Arch when it is missing, and refuses instance updates until the
libraries are installed. On Debian/Ubuntu that is
`sudo apt update && sudo apt install -y lib32gcc-s1 lib32stdc++6`.

You also need a Game Server Login Token (GSLT) for your server to show up
in the server browser.

## Users and roles

FragPanel supports multiple accounts with three roles; each role includes
the permissions of the roles below it:

| Role | Can |
| --- | --- |
| `viewer` | Read-only access: view instances, status, logs, config files and plugins; change their own password |
| `operator` | Viewer access plus start / stop / restart / update instances, use the RCON console, edit config files, run server setup, enable / disable plugins |
| `admin` | Operator access plus create / delete / quick-create instances, install SteamCMD, install / upload / delete plugins, change panel settings, and manage user accounts |

On first run the initial `admin` account is seeded from
`FRAGPANEL_PASSWORD`, or from a generated password printed once at startup
when the variable is unset. Changing the variable afterwards does not
replace stored users. Data from the earlier single-admin layout
(`admin.json`) is migrated to an `admin` user automatically at startup.

User accounts are managed through the admin-only `/api/users` endpoints
(create, change role, reset password, delete; the last admin cannot be
demoted or deleted) — see [docs/api.md](docs/api.md) for the full role
matrix. There is no user-management page in the web UI yet, and the web
login currently signs in as `admin`; `operator` and `viewer` accounts can
already be used through the API.

## Deployment

### Release binaries

Tagged releases (`v*`) publish archives for Linux and Windows
(amd64 and arm64) plus `checksums.txt` on the
[GitHub Releases page](https://github.com/zakonet/FragPanel/releases);
the Linux archives also include `deploy/fragpanel.service`. Keep the
downloaded files together and verify them with:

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

Set `FRAGPANEL_PASSWORD` in the environment before running the container, or leave it unset and read the generated initial password from `docker logs fragpanel`.

The image contains only the panel: it does not bundle SteamCMD, CS2, or
the 32-bit libraries SteamCMD needs on Linux (amd64), so the one-click
SteamCMD download inside the container will report the missing 32-bit
loader and instance updates will be refused. To run managed SteamCMD and
CS2 inside the container, extend the image with those libraries (on the
Debian base: `lib32gcc-s1` and `lib32stdc++6`) and check Valve's current
CS2 dedicated server requirements. Keep instance directories inside the
`/data` volume so they persist, and publish the game server's required
UDP ports separately from the panel's port 8080.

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

If no initial password was configured, find the generated password in the startup journal and save it. The unit stores panel data under `/var/lib/fragpanel` and runs with `ProtectSystem=strict`, so instance directories elsewhere are not writable by default: keep them under `/var/lib/fragpanel`, or add a `ReadWritePaths=` drop-in for instance directories elsewhere. The host still needs the 32-bit libraries described above for SteamCMD.

## Documentation

- [部署指南](docs/deployment.md) — one-line install walkthrough, systemd
  management, firewall ports, upgrade / uninstall, reverse proxy
- [常见问题](docs/faq.md) — 32-bit libraries, disk space, port conflicts,
  RCON, plugins, forgotten admin password
- [真机部署检查清单](docs/real-device-checklist.md) — ordered checklist for
  a first real-server deployment
- [API contract](docs/api.md)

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
