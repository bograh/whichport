export const REPO = "bograh/whichport";
export const REPO_URL = `https://github.com/${REPO}`;
export const RELEASES_URL = `${REPO_URL}/releases`;

export const INSTALL = {
  unix: `curl -fsSL https://raw.githubusercontent.com/${REPO}/main/install.sh | sh`,
  windows: `irm https://raw.githubusercontent.com/${REPO}/main/install.ps1 | iex`,
  go: `go install github.com/${REPO}@latest`,
};

export type CategoryName =
  | "System"
  | "Web Server"
  | "App Server"
  | "Database"
  | "Messaging"
  | "Container"
  | "Dev Tool"
  | "Desktop App"
  | "Unknown";

/** Same colours as the TUI's dark theme (internal/ui/styles.go). */
export const categories: { name: CategoryName; color: string; examples: string }[] = [
  { name: "System", color: "#A78BFA", examples: "sshd, systemd-resolved, CUPS, mDNS" },
  { name: "Web Server", color: "#34D399", examples: "nginx, Apache, Caddy, Traefik" },
  { name: "App Server", color: "#60A5FA", examples: "Vite, Next.js, Django, Spring Boot" },
  { name: "Database", color: "#FBBF24", examples: "PostgreSQL, MySQL, Redis, MongoDB" },
  { name: "Messaging", color: "#F472B6", examples: "RabbitMQ, Kafka, NATS, MQTT" },
  { name: "Container", color: "#22D3EE", examples: "docker-proxy, Podman, Kubernetes" },
  { name: "Dev Tool", color: "#A3E635", examples: "VS Code, Ollama, ngrok, Jupyter" },
  { name: "Desktop App", color: "#FB923C", examples: "Spotify, Slack, Zoom, browsers" },
  { name: "Unknown", color: "#9CA3AF", examples: "anything it can't place" },
];

export const catColor = (name: CategoryName) =>
  categories.find((c) => c.name === name)?.color ?? "#9CA3AF";

export interface DemoRow {
  port: number;
  proto: string;
  addr: string;
  pid: number;
  process: string;
  user: string;
  service: string;
  category: CategoryName;
  command: string;
  conns: number;
  why: string;
}

/** A plausible developer laptop, used by the terminal replica. */
export const demoRows: DemoRow[] = [
  { port: 22, proto: "tcp4+6", addr: "0.0.0.0", pid: 812, process: "sshd", user: "root", service: "OpenSSH server", category: "System", command: "sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups", conns: 1, why: "process name is sshd" },
  { port: 53, proto: "udp", addr: "127.0.0.53", pid: 640, process: "systemd-resolved", user: "systemd-resolve", service: "DNS resolver (systemd-resolved)", category: "System", command: "/usr/lib/systemd/systemd-resolved", conns: 0, why: "process name is systemd-resolved" },
  { port: 80, proto: "tcp4+6", addr: "0.0.0.0", pid: 1404, process: "nginx", user: "root", service: "nginx", category: "Web Server", command: "nginx: master process /usr/sbin/nginx -g daemon on;", conns: 3, why: "process name is nginx" },
  { port: 3000, proto: "tcp", addr: "127.0.0.1", pid: 41022, process: "node", user: "you", service: "Next.js dev server", category: "App Server", command: "node /app/node_modules/.bin/next dev", conns: 2, why: "Node.js running next dev" },
  { port: 5173, proto: "tcp", addr: "127.0.0.1", pid: 41388, process: "node", user: "you", service: "Vite dev server", category: "App Server", command: "node /web/node_modules/.bin/vite", conns: 1, why: "Node.js running vite" },
  { port: 5432, proto: "tcp", addr: "127.0.0.1", pid: 1290, process: "postgres", user: "postgres", service: "PostgreSQL", category: "Database", command: "/usr/lib/postgresql/17/bin/postgres -D /var/lib/postgresql/17/main", conns: 4, why: "process name is postgres" },
  { port: 5672, proto: "tcp4+6", addr: "0.0.0.0", pid: 2210, process: "beam.smp", user: "rabbitmq", service: "RabbitMQ", category: "Messaging", command: "/usr/lib/erlang/erts-15.2/bin/beam.smp -- -root /usr/lib/erlang -s rabbit boot", conns: 0, why: "Erlang VM running rabbit" },
  { port: 6379, proto: "tcp", addr: "127.0.0.1", pid: 1302, process: "redis-server", user: "redis", service: "Redis", category: "Database", command: "/usr/bin/redis-server 127.0.0.1:6379", conns: 6, why: "process name is redis-server" },
  { port: 8080, proto: "tcp4+6", addr: "0.0.0.0", pid: 2203, process: "docker-proxy", user: "root", service: "Docker port mapping → 172.17.0.2:80", category: "Container", command: "/usr/bin/docker-proxy -proto tcp -host-ip 0.0.0.0 -host-port 8080 -container-ip 172.17.0.2 -container-port 80", conns: 0, why: "process name is docker-proxy" },
  { port: 11434, proto: "tcp", addr: "127.0.0.1", pid: 980, process: "ollama", user: "you", service: "Ollama", category: "Dev Tool", command: "/usr/local/bin/ollama serve", conns: 0, why: "process name is ollama" },
  { port: 57621, proto: "udp", addr: "0.0.0.0", pid: 3311, process: "spotify", user: "you", service: "Spotify", category: "Desktop App", command: "/usr/share/spotify/spotify", conns: 0, why: "process name is spotify" },
];

export const cliExamples: [string, string][] = [
  ["whichport", "open the interactive view"],
  ["whichport 8080", "who is using port 8080? (exit code 1 if it's free)"],
  ["whichport 3000 5432", "check several ports at once"],
  ["whichport -l", "print a plain table of listening ports"],
  ["whichport -a -l", "include established connections"],
  ["whichport --json", "print JSON"],
  ["whichport -f postgres", "open the interactive view with a filter applied"],
  ["whichport --update", "update to the latest release"],
];

export const keys: [string, string][] = [
  ["↑ ↓  j k", "move"],
  ["/", "filter by port, process, service, user or text"],
  ["esc", "clear the filter"],
  ["tab  shift+tab", "switch category tab"],
  ["s", "change sort: port, process, category, PID"],
  ["a", "switch between listening ports and all sockets"],
  ["enter", "show or hide the detail panel"],
  ["x", "stop the selected process (asks first)"],
  ["r  p", "refresh now / pause auto-refresh"],
  ["?", "full help"],
  ["q", "quit"],
];

/** Mirrors the Requirements table in the repo README. */
export const requirements: [string, string, string][] = [
  ["Linux, macOS or Windows on amd64 or arm64", "Running whichport", "These are the platforms published on the releases page."],
  ["Nothing extra on Linux", "Running whichport", "It reads /proc directly."],
  ["lsof on macOS", "Running whichport", "Ships with macOS."],
  ["netstat and tasklist on Windows", "Running whichport", "Built into Windows."],
  ["sudo or an Administrator terminal", "Seeing processes owned by other users", "Optional. Without it, those ports still appear but the process is hidden."],
  ["sh, curl or wget, and tar", "Linux/macOS install script", ""],
  ["sha256sum or shasum", "Linux/macOS install script", "Optional. Used to verify the download against checksums.txt; skipped if neither is found."],
  ["PowerShell", "Windows install script", ""],
  ["Go 1.27.1 or later", "Building from source", ""],
];

/**
 * Latest release tag, read at build time the same way `whichport --update`
 * does (the /releases/latest redirect). Falls back to null when offline.
 */
export async function latestVersion(): Promise<string | null> {
  try {
    const res = await fetch(`${RELEASES_URL}/latest`, {
      method: "HEAD",
      redirect: "manual",
      signal: AbortSignal.timeout(4000),
    });
    const tag = res.headers.get("location")?.split("/").pop() ?? "";
    return /^v\d+\.\d+\.\d+$/.test(tag) ? tag : null;
  } catch {
    return null;
  }
}
