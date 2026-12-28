# whichport

whichport is a terminal tool for developers and sysadmins: it shows which network
ports are in use on your machine and which program, service or app server is
using each one. See it in action at
[bograh.github.io/whichport](https://bograh.github.io/whichport/).

## What it can do

- List every listening port, with the process, PID, user and command that own it.
- Name the service behind a port: PostgreSQL, Redis, nginx, SSH, Docker, and others.
- Recognise dev servers running on Node, Python, Java and similar runtimes, such
  as Vite, Next.js, Django, Spring Boot and Tomcat.
- Group ports into categories: System, Web Server, App Server, Database,
  Messaging, Container, Dev Tool, Desktop App.
- Show whether a port is reachable from the network or only from your machine,
  and how many active connections it has.
- Explain why each port got its category.
- Filter by port, process, service or user, and sort by port, process, category
  or PID.
- Show established connections as well as listening ports.
- Stop the process holding a port, after asking you to confirm.
- Refresh automatically every 2 seconds.
- Answer "what is using port 8080?" straight from the command line.
- Print a plain table or JSON for scripts.
- Tell you when a new version is out, and update itself.
- Run on Linux, macOS and Windows.

## Usage

Run `whichport` with no arguments to open the interactive view:

```
 ⚓ whichport  12 listening · 9 processes                                       ↻ 14:02:11
 All 12  System 3  Web Server 1  App Server 3  Database 2  Container 2  Dev Tool 1
   PORT▾  PROTO   ADDRESS      PID  PROCESS     USER      SERVICE                 CATEGORY
▌     22  tcp4+6  0.0.0.0      812  sshd        root      OpenSSH server          ● System
    3000  tcp     127.0.0.1  41022  node        you       Next.js dev server      ● App Server
    5432  tcp     127.0.0.1   1290  postgres    postgres  PostgreSQL              ● Database
    8080  tcp4+6  0.0.0.0     2203  docker-pr…  root      Docker port mapping →…  ● Container
╭──────────────────────────────────────────────────────────────────────────────────────────╮
│ Port 3000/tcp  Next.js dev server  ● App Server                                          │
│ Process     node  pid 41022  user you                                                    │
│ Command     node /app/node_modules/.bin/next dev                                         │
│ Listening   localhost only (127.0.0.1:3000) · 2 active connections                      │
│ Why         Node.js running next dev                                                     │
╰──────────────────────────────────────────────────────────────────────────────────────────╯
```

Other ways to run it:

```sh
whichport 8080           # who is using port 8080? (exit code 1 if it's free)
whichport 3000 5432      # check several ports at once
whichport -l             # print a plain table of listening ports
whichport -a -l          # include established connections
whichport --json         # print JSON
whichport -f postgres    # open the interactive view with a filter applied
whichport -version       # print the installed version
whichport --update       # update to the latest release
```

Keys in the interactive view:

| Key                | Action                                            |
| ------------------ | ------------------------------------------------- |
| `↑`/`↓`, `j`/`k`   | move                                              |
| `/`                | filter by port, process, service, user or text    |
| `esc`              | clear the filter                                  |
| `tab`/`shift+tab`  | switch category tab                               |
| `s`                | change sort: port, process, category, PID         |
| `a`                | switch between listening ports and all sockets    |
| `enter`            | show or hide the detail panel                     |
| `x`                | stop the selected process (asks for confirmation) |
| `r` / `p`          | refresh now / pause auto-refresh                  |
| `?`                | full help                                         |
| `q`                | quit                                              |

Ports owned by other users show the process as "(hidden)". To see every
process, run `sudo whichport` on Linux or macOS, or run it from an
Administrator terminal on Windows.

## Install

### Requirements

| Requirement | Needed for | Notes |
| --- | --- | --- |
| Linux, macOS or Windows on amd64 or arm64 | Running whichport | These are the platforms published on the releases page. |
| Nothing extra on Linux | Running whichport | It reads `/proc` directly. |
| `lsof` on macOS | Running whichport | Ships with macOS. |
| `netstat` and `tasklist` on Windows | Running whichport | Built into Windows. |
| `sudo` or an Administrator terminal | Seeing processes owned by other users | Optional. Without it, those ports still appear but the process is hidden. |
| `sh`, `curl` or `wget`, and `tar` | Linux/macOS install script | |
| `sha256sum` or `shasum` | Linux/macOS install script | Optional. Used to verify the download against `checksums.txt`; skipped if neither is found. |
| PowerShell | Windows install script | |
| Go 1.27.1 or later | Building from source | |

### Linux / macOS

```sh
curl -fsSL https://raw.githubusercontent.com/bograh/whichport/main/install.sh | sh
```

This downloads the latest release, checks it against `checksums.txt` and
installs the binary to `/usr/local/bin`, or to `~/.local/bin` if
`/usr/local/bin` isn't writable. If the chosen folder isn't on your `PATH`, the
script tells you what to add.

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/bograh/whichport/main/install.ps1 | iex
```

This downloads the latest release, checks it against `checksums.txt`, installs
`whichport.exe` to `%LOCALAPPDATA%\Programs\whichport` and adds that folder to
your user `PATH`. It works right away in the terminal you installed from;
restart any other open terminals to pick it up.

### Install options

Both install scripts read these environment variables:

| Variable | Effect | Example |
| --- | --- | --- |
| `WHICHPORT_VERSION` | Install a specific release instead of the latest | `WHICHPORT_VERSION=v0.1.0` |
| `INSTALL_DIR` | Install somewhere other than the default folder | `INSTALL_DIR=$HOME/bin` |

On Linux or macOS, set them before `sh`:

```sh
curl -fsSL https://raw.githubusercontent.com/bograh/whichport/main/install.sh | WHICHPORT_VERSION=v0.1.0 sh
```

### From source

```sh
go install github.com/bograh/whichport@latest
```

To publish a new version, see [RELEASE.md](RELEASE.md).

### Updating

When a newer release is out, whichport asks on start whether to update. Press
`y` to update and restart, `n` to be asked again next time, or `s` to skip
that version. It checks GitHub at most once a day, in the background.

You can also update at any time:

```sh
whichport --update
```

If whichport is installed in a folder you can't write to, such as
`/usr/local/bin`, run `sudo whichport --update`. On Windows, use an
Administrator terminal.

To turn off the check on start, pass `--no-update-check` or set
`WHICHPORT_NO_UPDATE_CHECK=1`.

Versions before v0.2.0 have no updater. To upgrade from one of those, run the
install command again.
