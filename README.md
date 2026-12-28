# whichport

See which ports are in use on your machine, and what is using them: system
daemons, databases, web servers, dev servers, containers and desktop apps.

`whichport` is an interactive terminal UI built with
[Bubble Tea](https://github.com/charmbracelet/bubbletea). It can also run as a
plain CLI for scripts.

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

## Install

**Linux / macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/bograh/whichport/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/bograh/whichport/main/install.ps1 | iex
```

Both installers download the latest release and check it against
`checksums.txt`. To pin a version, set `WHICHPORT_VERSION=v0.1.0`. To choose
the install location, set `INSTALL_DIR`.

**From source**

```sh
go install github.com/bograh/whichport@latest
```

## Usage

```sh
whichport                # interactive explorer
whichport 8080           # who is using port 8080? (exit code 1 if free)
whichport 3000 5432      # several ports at once
whichport -l             # plain table of listening ports
whichport -a -l          # include established connections
whichport --json         # machine-readable output
whichport -f postgres    # open the TUI with a filter applied
```

Run with `sudo` (or as Administrator on Windows) to see processes owned by
other users. Without it those ports still appear, but the owning process is
hidden.

### Keys

| Key                | Action                                          |
| ------------------ | ----------------------------------------------- |
| `↑`/`↓`, `j`/`k`   | move                                            |
| `/`                | filter by port, process, service, user or text  |
| `tab`/`shift+tab`  | cycle category tabs                             |
| `s`                | cycle sort: port, process, category, pid        |
| `a`                | toggle listening-only / all sockets             |
| `enter`            | toggle the detail panel                         |
| `x`                | stop the selected process (asks for confirmation) |
| `r` / `p`          | refresh now / pause auto-refresh                |
| `?`                | full help                                       |
| `q`                | quit                                            |

## How it works

| Platform | Source                                                                 |
| -------- | ---------------------------------------------------------------------- |
| Linux    | reads `/proc/net/{tcp,tcp6,udp,udp6}` and maps socket inodes to processes via `/proc/<pid>/fd`; no external tools |
| macOS    | `lsof -nP -iTCP -iUDP`                                                 |
| Windows  | `netstat -ano`, `tasklist`, and `QueryFullProcessImageName`            |

Each socket is classified in this order:

1. By process name (`postgres`, `nginx`, `sshd`, `docker-proxy`, …).
2. For generic runtimes (`node`, `python`, `java`, …), by the command line
   (Vite, Next.js, Django, Spring Boot, Tomcat, Kafka, …).
3. By container cgroup, on Linux.
4. By well-known port numbers.

The detail panel's **Why** row tells you which rule matched.

## Releasing

Releases are built by [GoReleaser](https://goreleaser.com) when a version tag
is pushed:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The `release` workflow builds `linux`, `darwin` and `windows` binaries for
`amd64` and `arm64`, and publishes them with `checksums.txt` to GitHub
Releases. The installers fetch from there. To test a release locally, run
`goreleaser release --snapshot --clean`.
