package scanner

import "testing"

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		e    Entry
		svc  string
		cat  Category
	}{
		{"postgres by name", Entry{Process: "postgres", PID: 10, LocalPort: 5432}, "PostgreSQL", CatDatabase},
		{"nginx", Entry{Process: "nginx", PID: 10, LocalPort: 80}, "nginx", CatWeb},
		{"vite via node", Entry{Process: "node", PID: 10, LocalPort: 5173, Cmdline: "node /app/node_modules/.bin/vite"}, "Vite dev server", CatAppServer},
		{"generic node", Entry{Process: "node", PID: 10, LocalPort: 4321, Cmdline: "node server.js"}, "Node.js app", CatAppServer},
		{"serve does not match observer", Entry{Process: "python3", PID: 10, LocalPort: 4321, Cmdline: "python3 observer.py"}, "Python app", CatAppServer},
		{"spring boot", Entry{Process: "java", PID: 10, LocalPort: 8080, Cmdline: "java -jar app.jar org.springframework.boot.loader.JarLauncher"}, "Spring Boot", CatAppServer},
		{"docker-proxy", Entry{Process: "docker-proxy", PID: 10, LocalPort: 8080, Cmdline: "/usr/bin/docker-proxy -proto tcp -host-ip 0.0.0.0 -host-port 8080 -container-ip 172.17.0.2 -container-port 80"}, "Docker port mapping → 172.17.0.2:80", CatContainer},
		{"windows exe", Entry{Process: "sqlservr", PID: 10, LocalPort: 1433, Exe: `C:\Program Files\SQL\sqlservr.exe`}, "SQL Server", CatDatabase},
		{"hidden ssh", Entry{UID: 0, LocalPort: 22}, "SSH", CatSystem},
		{"hidden root privileged", Entry{UID: 0, LocalPort: 700}, "", CatSystem},
		{"hidden root high port", Entry{UID: 0, LocalPort: 45000}, "", CatUnknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := c.e
			classify(&e)
			if e.Service != c.svc || e.Category != c.cat {
				t.Errorf("got (%q, %v), want (%q, %v)", e.Service, e.Category, c.svc, c.cat)
			}
		})
	}
}

func TestMergeDualStack(t *testing.T) {
	es := []Entry{
		{Proto: "tcp", LocalAddr: "0.0.0.0", LocalPort: 80, State: "LISTEN", PID: 1},
		{Proto: "tcp6", LocalAddr: "::", LocalPort: 80, State: "LISTEN", PID: 1},
		{Proto: "tcp6", LocalAddr: "::", LocalPort: 81, State: "LISTEN", PID: 1},
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 82, State: "LISTEN", PID: 1},
		{Proto: "tcp6", LocalAddr: "::1", LocalPort: 82, State: "LISTEN", PID: 2}, // different owner
	}
	out := mergeDualStack(es)
	if len(out) != 4 {
		t.Fatalf("got %d entries, want 4: %+v", len(out), out)
	}
	if !out[0].DualStack || out[0].ProtoLabel() != "tcp4+6" {
		t.Errorf("port 80 should be merged, got %+v", out[0])
	}
	for _, e := range out[1:] {
		if e.DualStack {
			t.Errorf("unexpected merge: %+v", e)
		}
	}
}

func TestLocalFormatting(t *testing.T) {
	if got := (Entry{LocalAddr: "::1", LocalPort: 5432}).Local(); got != "[::1]:5432" {
		t.Errorf("got %q", got)
	}
	if got := (Entry{LocalAddr: "127.0.0.1"}).Exposure(); got != "localhost only" {
		t.Errorf("got %q", got)
	}
}
