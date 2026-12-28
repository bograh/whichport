package scanner

import (
	"path/filepath"
	"strings"
)

// Category is a broad bucket describing what kind of thing owns a port.
type Category int

const (
	CatSystem Category = iota
	CatWeb
	CatAppServer
	CatDatabase
	CatMessaging
	CatContainer
	CatDevTool
	CatDesktop
	CatUnknown
	categoryCount
)

// Categories lists every category in display order.
func Categories() []Category {
	out := make([]Category, 0, categoryCount)
	for c := Category(0); c < categoryCount; c++ {
		out = append(out, c)
	}
	return out
}

func (c Category) String() string {
	return [...]string{
		"System", "Web Server", "App Server", "Database", "Messaging",
		"Container", "Dev Tool", "Desktop App", "Unknown",
	}[c]
}

func (c Category) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// procRule matches a process by executable name.
type procRule struct {
	names   []string // exact base names (lowercase)
	service string
	cat     Category
}

var procRules = []procRule{
	// System daemons
	{[]string{"sshd"}, "OpenSSH server", CatSystem},
	{[]string{"systemd", "init"}, "systemd", CatSystem},
	{[]string{"systemd-resolved"}, "DNS resolver (systemd-resolved)", CatSystem},
	{[]string{"systemd-network", "systemd-networkd"}, "systemd-networkd", CatSystem},
	{[]string{"systemd-timesyncd", "chronyd", "ntpd"}, "Time sync", CatSystem},
	{[]string{"dnsmasq", "named", "unbound", "coredns"}, "DNS server", CatSystem},
	{[]string{"avahi-daemon", "mdnsresponder"}, "mDNS / Bonjour", CatSystem},
	{[]string{"cupsd", "cups-browsed"}, "CUPS printing", CatSystem},
	{[]string{"rpcbind", "rpc.statd", "rpc.mountd", "nfsd"}, "RPC / NFS", CatSystem},
	{[]string{"smbd", "nmbd"}, "Samba file sharing", CatSystem},
	{[]string{"dhclient", "dhcpcd", "dhcpd", "networkmanager"}, "Network / DHCP", CatSystem},
	{[]string{"exim4", "exim", "postfix", "master", "sendmail", "dovecot"}, "Mail server", CatSystem},
	{[]string{"xrdp", "xrdp-sesman", "vncserver", "xvnc"}, "Remote desktop", CatSystem},
	{[]string{"launchd", "rapportd", "controlce", "sharingd", "remoted"}, "macOS system service", CatSystem},
	{[]string{"cockpit-ws"}, "Cockpit", CatSystem},
	{[]string{"system", "svchost", "lsass", "services", "wininit", "spoolsv", "system idle"}, "Windows system service", CatSystem},
	{[]string{"tailscaled", "wireguard", "openvpn", "zerotier-one"}, "VPN", CatSystem},

	// Web servers / proxies
	{[]string{"nginx"}, "nginx", CatWeb},
	{[]string{"apache2", "httpd"}, "Apache httpd", CatWeb},
	{[]string{"caddy"}, "Caddy", CatWeb},
	{[]string{"traefik"}, "Traefik", CatWeb},
	{[]string{"haproxy"}, "HAProxy", CatWeb},
	{[]string{"envoy"}, "Envoy proxy", CatWeb},
	{[]string{"lighttpd"}, "lighttpd", CatWeb},
	{[]string{"w3wp", "inetinfo"}, "IIS", CatWeb},

	// Databases & caches
	{[]string{"postgres", "postmaster"}, "PostgreSQL", CatDatabase},
	{[]string{"mysqld", "mariadbd", "mariadb"}, "MySQL / MariaDB", CatDatabase},
	{[]string{"sqlservr"}, "SQL Server", CatDatabase},
	{[]string{"mongod", "mongos"}, "MongoDB", CatDatabase},
	{[]string{"redis-server", "redis-sentinel"}, "Redis", CatDatabase},
	{[]string{"valkey-server"}, "Valkey", CatDatabase},
	{[]string{"memcached"}, "Memcached", CatDatabase},
	{[]string{"clickhouse", "clickhouse-server"}, "ClickHouse", CatDatabase},
	{[]string{"influxd"}, "InfluxDB", CatDatabase},
	{[]string{"etcd"}, "etcd", CatDatabase},
	{[]string{"cockroach"}, "CockroachDB", CatDatabase},
	{[]string{"couchdb"}, "CouchDB", CatDatabase},
	{[]string{"neo4j"}, "Neo4j", CatDatabase},
	{[]string{"surreal"}, "SurrealDB", CatDatabase},
	{[]string{"meilisearch"}, "Meilisearch", CatDatabase},
	{[]string{"typesense-server"}, "Typesense", CatDatabase},
	{[]string{"minio"}, "MinIO", CatDatabase},

	// Messaging
	{[]string{"rabbitmq-server", "epmd"}, "RabbitMQ / Erlang", CatMessaging},
	{[]string{"nats-server"}, "NATS", CatMessaging},
	{[]string{"mosquitto"}, "Mosquitto MQTT", CatMessaging},

	// Containers & orchestration
	{[]string{"docker-proxy"}, "Docker port mapping", CatContainer},
	{[]string{"dockerd", "containerd", "com.docker.backend", "com.docker.vpnkit", "vpnkit"}, "Docker", CatContainer},
	{[]string{"podman", "conmon", "rootlessport", "slirp4netns", "pasta"}, "Podman", CatContainer},
	{[]string{"kubelet", "kube-proxy", "kube-apiserver", "k3s", "k3s-server"}, "Kubernetes", CatContainer},
	{[]string{"kubectl"}, "kubectl port-forward", CatContainer},
	{[]string{"colima", "limactl", "orbstack"}, "Container VM", CatContainer},

	// Dev tools
	{[]string{"code", "code-server", "code-insiders", "cursor"}, "VS Code", CatDevTool},
	{[]string{"gopls", "rust-analyzer"}, "Language server", CatDevTool},
	{[]string{"ollama"}, "Ollama", CatDevTool},
	{[]string{"ngrok", "cloudflared"}, "Tunnel", CatDevTool},
	{[]string{"adb"}, "Android Debug Bridge", CatDevTool},
	{[]string{"dlv"}, "Delve debugger", CatDevTool},
	{[]string{"mailhog", "mailpit"}, "Mail catcher", CatDevTool},

	// Desktop apps
	{[]string{"spotify"}, "Spotify", CatDesktop},
	{[]string{"slack"}, "Slack", CatDesktop},
	{[]string{"discord"}, "Discord", CatDesktop},
	{[]string{"zoom", "zoom.us"}, "Zoom", CatDesktop},
	{[]string{"chrome", "chromium", "google-chrome", "firefox", "msedge", "brave"}, "Web browser", CatDesktop},
	{[]string{"steam"}, "Steam", CatDesktop},
	{[]string{"dropbox"}, "Dropbox", CatDesktop},
	{[]string{"syncthing"}, "Syncthing", CatDesktop},
	{[]string{"kdeconnectd"}, "KDE Connect", CatDesktop},
}

// runtimeHints identify app servers that run on a generic runtime
// (node, python, java…) by looking at the command line.
var runtimeHints = []struct {
	needle  string
	service string
	cat     Category
}{
	{"next dev", "Next.js dev server", CatAppServer},
	{"next-server", "Next.js server", CatAppServer},
	{"next start", "Next.js server", CatAppServer},
	{"vite", "Vite dev server", CatAppServer},
	{"webpack", "webpack dev server", CatAppServer},
	{"nuxt", "Nuxt server", CatAppServer},
	{"astro", "Astro dev server", CatAppServer},
	{"remix", "Remix server", CatAppServer},
	{"react-scripts", "Create React App", CatAppServer},
	{"angular", "Angular dev server", CatAppServer},
	{"nest", "NestJS server", CatAppServer},
	{"expo", "Expo dev server", CatAppServer},
	{"metro", "Metro bundler", CatAppServer},
	{"storybook", "Storybook", CatAppServer},
	{"nodemon", "nodemon", CatAppServer},
	{"ts-node", "ts-node app", CatAppServer},
	{"tsx", "tsx app", CatAppServer},
	{"pm2", "PM2 managed app", CatAppServer},
	{"manage.py runserver", "Django dev server", CatAppServer},
	{"gunicorn", "Gunicorn", CatAppServer},
	{"uvicorn", "Uvicorn", CatAppServer},
	{"hypercorn", "Hypercorn", CatAppServer},
	{"fastapi", "FastAPI", CatAppServer},
	{"flask", "Flask", CatAppServer},
	{"streamlit", "Streamlit", CatAppServer},
	{"jupyter", "Jupyter", CatDevTool},
	{"http.server", "Python http.server", CatWeb},
	{"celery", "Celery worker", CatMessaging},
	{"spring-boot", "Spring Boot", CatAppServer},
	{"springframework", "Spring Boot", CatAppServer},
	{"catalina", "Apache Tomcat", CatAppServer},
	{"tomcat", "Apache Tomcat", CatAppServer},
	{"jetty", "Jetty", CatAppServer},
	{"wildfly", "WildFly", CatAppServer},
	{"jboss", "JBoss", CatAppServer},
	{"quarkus", "Quarkus", CatAppServer},
	{"rabbit", "RabbitMQ", CatMessaging},
	{"couchdb", "CouchDB", CatDatabase},
	{"kafka", "Apache Kafka", CatMessaging},
	{"zookeeper", "ZooKeeper", CatMessaging},
	{"elasticsearch", "Elasticsearch", CatDatabase},
	{"opensearch", "OpenSearch", CatDatabase},
	{"cassandra", "Cassandra", CatDatabase},
	{"solr", "Apache Solr", CatDatabase},
	{"gradle", "Gradle daemon", CatDevTool},
	{"kotlin-daemon", "Kotlin daemon", CatDevTool},
	{"jetbrains", "JetBrains IDE", CatDevTool},
	{"rails server", "Rails server", CatAppServer},
	{"puma", "Puma (Rails)", CatAppServer},
	{"unicorn", "Unicorn (Rails)", CatAppServer},
	{"artisan serve", "Laravel dev server", CatAppServer},
	{"php-fpm", "PHP-FPM", CatAppServer},
	{"hugo server", "Hugo dev server", CatAppServer},
	{"live-server", "live-server", CatAppServer},
	{"http-server", "http-server", CatWeb},
	{"serve", "static server", CatWeb},
}

var runtimes = map[string]string{
	"node": "Node.js", "nodejs": "Node.js", "bun": "Bun", "deno": "Deno",
	"python": "Python", "python3": "Python", "java": "Java (JVM)",
	"ruby": "Ruby", "php": "PHP", "dotnet": ".NET", "beam.smp": "Erlang VM",
	"php-fpm": "PHP-FPM", "puma": "Puma", "gunicorn": "Gunicorn", "uvicorn": "Uvicorn",
}

// wellKnown maps ports to service names, used when the process is unknown
// or generic.
var wellKnown = map[int]struct {
	service string
	cat     Category
}{
	20: {"FTP data", CatSystem}, 21: {"FTP", CatSystem}, 22: {"SSH", CatSystem},
	23: {"Telnet", CatSystem}, 25: {"SMTP", CatSystem}, 53: {"DNS", CatSystem},
	67: {"DHCP server", CatSystem}, 68: {"DHCP client", CatSystem}, 69: {"TFTP", CatSystem},
	80: {"HTTP", CatWeb}, 88: {"Kerberos", CatSystem}, 110: {"POP3", CatSystem},
	111: {"RPC portmapper", CatSystem}, 123: {"NTP", CatSystem}, 135: {"MS RPC", CatSystem},
	137: {"NetBIOS name", CatSystem}, 138: {"NetBIOS datagram", CatSystem},
	139: {"NetBIOS session", CatSystem}, 143: {"IMAP", CatSystem}, 161: {"SNMP", CatSystem},
	389: {"LDAP", CatSystem}, 443: {"HTTPS", CatWeb}, 445: {"SMB", CatSystem},
	465: {"SMTPS", CatSystem}, 514: {"Syslog", CatSystem}, 546: {"DHCPv6 client", CatSystem},
	547: {"DHCPv6 server", CatSystem}, 587: {"SMTP submission", CatSystem},
	631: {"IPP / CUPS", CatSystem}, 636: {"LDAPS", CatSystem}, 993: {"IMAPS", CatSystem},
	995: {"POP3S", CatSystem}, 1433: {"SQL Server", CatDatabase}, 1521: {"Oracle DB", CatDatabase},
	1883: {"MQTT", CatMessaging}, 2049: {"NFS", CatSystem}, 2375: {"Docker API", CatContainer},
	2376: {"Docker API (TLS)", CatContainer}, 2379: {"etcd client", CatDatabase},
	2380: {"etcd peer", CatDatabase}, 3000: {"Dev server (common)", CatAppServer},
	3306: {"MySQL", CatDatabase}, 3389: {"RDP", CatSystem}, 4200: {"Angular dev (common)", CatAppServer},
	4222: {"NATS", CatMessaging}, 5000: {"Dev server (common)", CatAppServer},
	5173: {"Vite dev (common)", CatAppServer}, 5353: {"mDNS", CatSystem},
	5355: {"LLMNR", CatSystem}, 5432: {"PostgreSQL", CatDatabase}, 5672: {"AMQP / RabbitMQ", CatMessaging},
	5900: {"VNC", CatSystem}, 6379: {"Redis", CatDatabase}, 6443: {"Kubernetes API", CatContainer},
	8000: {"HTTP alt (common)", CatAppServer}, 8080: {"HTTP alt (common)", CatAppServer},
	8443: {"HTTPS alt", CatWeb}, 8888: {"HTTP alt / Jupyter", CatAppServer},
	9000: {"HTTP alt / PHP-FPM", CatAppServer}, 9090: {"Prometheus (common)", CatDevTool},
	9092: {"Kafka", CatMessaging}, 9200: {"Elasticsearch", CatDatabase},
	9229: {"Node.js inspector", CatDevTool}, 10250: {"Kubelet API", CatContainer},
	11211: {"Memcached", CatDatabase}, 11434: {"Ollama", CatDevTool},
	15672: {"RabbitMQ admin", CatMessaging}, 27017: {"MongoDB", CatDatabase},
}

func classify(e *Entry) {
	name := strings.ToLower(e.Process)
	exeBase := strings.ToLower(filepath.Base(e.Exe))
	exeBase = strings.TrimSuffix(exeBase, ".exe")
	cmd := strings.ToLower(e.Cmdline)

	// 1. Specific process names.
	for _, r := range procRules {
		for _, n := range r.names {
			if name == n || exeBase == n || strings.HasPrefix(name, n+":") {
				e.Service, e.Category = r.service, r.cat
				e.Reason = "process name is " + e.Process
				if r.cat == CatContainer && name == "docker-proxy" {
					if ip := flagValue(e.Cmdline, "-container-ip"); ip != "" {
						e.Service += " → " + ip + ":" + flagValue(e.Cmdline, "-container-port")
					}
				}
				return
			}
		}
	}

	// 2. Generic runtimes: inspect the command line for frameworks.
	if rt, ok := runtimes[name]; ok || runtimes[exeBase] != "" {
		if !ok {
			rt = runtimes[exeBase]
		}
		for _, h := range runtimeHints {
			if containsWord(cmd, h.needle) {
				e.Service, e.Category = h.service, h.cat
				e.Reason = rt + " running " + h.needle
				return
			}
		}
		e.Service, e.Category = rt+" app", CatAppServer
		e.Reason = "generic " + rt + " process"
		if wk, ok := wellKnown[e.LocalPort]; ok {
			e.Service = rt + " · " + wk.service
		}
		if e.InContainer {
			e.Category = CatContainer
		}
		return
	}

	// 3. Anything inside a container namespace.
	if e.InContainer {
		e.Category = CatContainer
		e.Reason = "process runs inside a container"
		if wk, ok := wellKnown[e.LocalPort]; ok {
			e.Service = wk.service
		}
		return
	}

	// 4. Fall back to the port number.
	if wk, ok := wellKnown[e.LocalPort]; ok {
		e.Service, e.Category = wk.service, wk.cat
		e.Reason = "well-known port"
		if wk.cat == CatAppServer {
			e.Category = CatUnknown
			e.Reason = "port commonly used by dev servers"
		}
		return
	}

	// 5. Root-owned privileged ports are almost always system services.
	if e.UID == 0 && e.LocalPort < 1024 {
		e.Category = CatSystem
		e.Reason = "privileged port owned by root"
		return
	}
	if !e.Owned() && e.UID == 0 {
		e.Category = CatUnknown
		e.Reason = "owned by root: a system daemon or Docker port mapping (" + ElevateHint + " to see which)"
		return
	}

	e.Category = CatUnknown
	if !e.Owned() {
		e.Reason = "process not visible (" + ElevateHint + " for full details)"
	}
}

// containsWord reports whether needle occurs in s at a word-ish boundary,
// so "serve" does not match "observer".
func containsWord(s, needle string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], needle)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(needle)
		if (start == 0 || isSep(s[start-1])) && (end == len(s) || isSep(s[end])) {
			return true
		}
		i = start + 1
	}
}

func isSep(b byte) bool {
	switch b {
	case ' ', '/', '\\', '.', '-', '_', ':', '@', '=', '"', '\'':
		return true
	}
	return false
}

func flagValue(cmdline, flag string) string {
	f := strings.Fields(cmdline)
	for i := 0; i < len(f)-1; i++ {
		if f[i] == flag {
			return f[i+1]
		}
	}
	return ""
}
