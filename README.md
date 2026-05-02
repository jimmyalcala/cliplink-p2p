# ClipLink

**Copy on one device, paste on another.**

ClipLink syncs your clipboard between macOS and Windows over your local network. No cloud, no account, no internet required — just a direct encrypted connection between your devices.

## Features

- **Direct P2P** — device-to-device, no server in the middle
- **End-to-end encrypted** — AES-256-GCM with key derived from your password
- **macOS + Windows** — single binary, no dependencies
- **Background service** — start/stop/restart with log management
- **Autostart** — runs automatically when you log in
- **Auto-reconnect** — if a device goes offline, it reconnects automatically
- **Fast** — 500ms clipboard polling, near-instant sync
- **Simple** — one command to connect, one password to share

## Install

### macOS (Apple Silicon)

```bash
sudo curl -fsSL https://github.com/jimmyalcala/cliplink-p2p/releases/latest/download/cliplink-macos-arm64 -o /usr/local/bin/cliplink && sudo chmod +x /usr/local/bin/cliplink
```

### macOS (Intel)

```bash
sudo curl -fsSL https://github.com/jimmyalcala/cliplink-p2p/releases/latest/download/cliplink-macos-amd64 -o /usr/local/bin/cliplink && sudo chmod +x /usr/local/bin/cliplink
```

### Windows (PowerShell)

```powershell
New-Item -ItemType Directory -Force -Path "$env:LOCALAPPDATA\ClipLink" | Out-Null
Invoke-WebRequest -Uri "https://github.com/jimmyalcala/cliplink-p2p/releases/latest/download/cliplink-windows-amd64.exe" -OutFile "$env:LOCALAPPDATA\ClipLink\cliplink.exe"
$p = [Environment]::GetEnvironmentVariable("Path","User"); if ($p -notlike "*ClipLink*") { [Environment]::SetEnvironmentVariable("Path","$p;$env:LOCALAPPDATA\ClipLink","User") }
```

Open a new terminal after installing.

### Build from source

```bash
git clone https://github.com/jimmyalcala/cliplink-p2p.git
cd cliplink-p2p
go build -o cliplink ./cmd/cliplink-agent
```

## Quick Start

**Device A** (e.g., your Mac):

```bash
cliplink connect
```

It will show your IP and wait for connections.

**Device B** (e.g., your Windows PC):

```bash
cliplink connect 192.168.1.42
```

Enter the **same password** on both devices. That's it — copy on one, paste on the other.

## Run in Background

Start as a background service (survives terminal close):

```bash
cliplink start -p mypassword                    # listener
cliplink start 192.168.1.42 -p mypassword       # connect to peer
```

Manage the service:

```bash
cliplink status          # show if running
cliplink logs            # view recent logs
cliplink logs -f         # follow logs in real time
cliplink stop            # stop the service
cliplink restart 192.168.1.42 -p mypassword     # restart
```

## Start on Login

Run ClipLink automatically when you log in:

```bash
cliplink install -p mypassword                   # listener mode
cliplink install 192.168.1.42 -p mypassword      # connect to peer on login
```

> **Windows:** Run PowerShell as **Administrator** (right-click → "Run as Administrator") to use `install`. This is required to create the scheduled task. If you don't want to use admin, use `cliplink start -p <password>` instead — it works without admin but won't auto-start on login.

Remove autostart:

```bash
cliplink uninstall
```

## All Commands

```
Interactive:
  cliplink connect                          Listen for connections
  cliplink connect <ip>                     Connect to a device

Background service:
  cliplink start -p <password>              Start listening in background
  cliplink start <ip> -p <password>         Start and connect in background
  cliplink stop                             Stop background service
  cliplink restart <ip> -p <password>       Restart service
  cliplink status                           Show if running
  cliplink logs                             View recent logs
  cliplink logs -f                          Follow logs in real time

Autostart (run on login):
  cliplink install -p <password>            Start on login (listener)
  cliplink install <ip> -p <password>       Start on login (connect to peer)
  cliplink uninstall                        Remove autostart

Other:
  cliplink version                          Show version
  cliplink help                             Show this help
```

## How it Works

1. Both devices connect via WebSocket on port **19283**
2. A shared encryption key is derived from your password (PBKDF2 + AES-256-GCM)
3. When you copy text, it's encrypted and sent to the peer
4. The peer decrypts it and writes to the local clipboard
5. Loop prevention ensures clipboard changes don't echo back

```
┌──────────┐    WebSocket (encrypted)    ┌──────────┐
│  macOS   │ ◄──────────────────────────► │ Windows  │
│ clipboard│    port 19283, LAN only     │ clipboard│
└──────────┘                              └──────────┘
```

## Security

- **Encryption**: AES-256-GCM — military-grade symmetric encryption
- **Key derivation**: PBKDF2-SHA256 with 100,000 iterations
- **No server**: data never leaves your local network
- **No account**: nothing stored in any cloud
- **Open source**: audit the code yourself

## Project Structure

```
cliplink/
  cmd/cliplink-agent/       Entry point and CLI
  internal/
    clipboard/              Platform-specific clipboard read/write
    crypto/                 AES-256-GCM encryption + PBKDF2 key derivation
    hashing/                SHA-256 content hashing
    logger/                 Structured logging
    p2p/                    WebSocket P2P server + client
    service/                Background service + autostart management
```

## Requirements

- macOS 12+ or Windows 10+
- Both devices on the same network
- Go 1.23+ (only for building from source)

## License

MIT
