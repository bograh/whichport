// Command whichport shows which ports are in use on this machine and which
// process, service or app server owns each one.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/bograh/whichport/internal/scanner"
	"github.com/bograh/whichport/internal/ui"
	"github.com/bograh/whichport/internal/update"
	tea "github.com/charmbracelet/bubbletea"
)

var version = "dev"

const usage = `whichport — see which ports are in use and who is using them.

Usage:
  whichport                 interactive explorer (TUI)
  whichport <port>...       show what is using the given port(s)
  whichport -l              print a table of listening ports and exit
  whichport --json          print listening ports as JSON and exit
  whichport --update        update whichport to the latest release

Flags:
`

func main() {
	var (
		list    = flag.Bool("l", false, "print a plain table instead of the interactive view")
		asJSON  = flag.Bool("json", false, "print JSON instead of the interactive view")
		all     = flag.Bool("a", false, "include non-listening sockets (established connections, etc.)")
		filter  = flag.String("f", "", "start the interactive view with this filter")
		showVer = flag.Bool("version", false, "print version and exit")
		doUpd   = flag.Bool("update", false, "update whichport to the latest release and exit")
		noCheck = flag.Bool("no-update-check", false, "don't check for a new release on start (or set WHICHPORT_NO_UPDATE_CHECK=1)")
	)
	flag.BoolVar(list, "list", false, "alias for -l")
	flag.BoolVar(all, "all", false, "alias for -a")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flag.PrintDefaults()
	}
	flag.Parse()

	update.CleanupOld()
	cur := currentVersion()

	if *showVer {
		fmt.Println("whichport", cur)
		return
	}
	if *doUpd {
		os.Exit(runUpdate(cur))
	}

	var ports []int
	for _, a := range flag.Args() {
		p, err := strconv.Atoi(strings.TrimPrefix(a, ":"))
		if err != nil || p < 1 || p > 65535 {
			fmt.Fprintf(os.Stderr, "whichport: %q is not a valid port\n", a)
			os.Exit(2)
		}
		ports = append(ports, p)
	}

	interactive := len(ports) == 0 && !*list && !*asJSON && isTerminal(os.Stdout)
	if interactive {
		check := !*noCheck && os.Getenv("WHICHPORT_NO_UPDATE_CHECK") == ""
		p := tea.NewProgram(ui.New(ui.Config{All: *all, Filter: *filter, Version: cur, CheckUpdates: check}), tea.WithAltScreen())
		final, err := p.Run()
		if err != nil {
			fmt.Fprintln(os.Stderr, "whichport:", err)
			os.Exit(1)
		}
		if m, ok := final.(ui.Model); ok {
			if v, ok := m.UpdatedTo(); ok {
				fmt.Printf("✓ Updated whichport v%s → v%s. Restarting…\n", cur, v)
				if err := update.Restart(); err != nil {
					fmt.Fprintln(os.Stderr, "whichport: restart failed, run whichport again:", err)
					os.Exit(1)
				}
			}
		}
		return
	}

	res, err := scanner.Scan(scanner.Options{All: *all || len(ports) > 0})
	if err != nil {
		fmt.Fprintln(os.Stderr, "whichport:", err)
		os.Exit(1)
	}
	entries := res.Entries
	if len(ports) > 0 {
		entries = filterPorts(entries, ports)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(entries); err != nil {
			fmt.Fprintln(os.Stderr, "whichport:", err)
			os.Exit(1)
		}
	} else if len(ports) > 0 {
		os.Exit(printPortReport(ports, entries, res.Partial))
	} else {
		printTable(entries, *all)
	}
	if res.Partial && !*asJSON {
		fmt.Fprintln(os.Stderr, "\nnote: some sockets belong to other users; "+scanner.ElevateHint+" to see every process.")
	}
}

// filterPorts keeps listeners on the requested ports plus any connections
// whose local port matches.
func filterPorts(es []scanner.Entry, ports []int) []scanner.Entry {
	want := map[int]bool{}
	for _, p := range ports {
		want[p] = true
	}
	var out []scanner.Entry
	for _, e := range es {
		if want[e.LocalPort] {
			out = append(out, e)
		}
	}
	return out
}

func printPortReport(ports []int, es []scanner.Entry, partial bool) int {
	code := 0
	for i, p := range ports {
		if i > 0 {
			fmt.Println()
		}
		var listeners, conns []scanner.Entry
		for _, e := range es {
			if e.LocalPort != p {
				continue
			}
			if e.Listening() {
				listeners = append(listeners, e)
			} else {
				conns = append(conns, e)
			}
		}
		if len(listeners) == 0 && len(conns) == 0 {
			fmt.Printf("Port %d is free.\n", p)
			code = 1
			continue
		}
		if len(listeners) == 0 {
			fmt.Printf("Port %d: nothing is listening, but %d connection(s) use it locally.\n", p, len(conns))
		}
		for _, e := range listeners {
			fmt.Printf("Port %d/%s — %s\n", p, e.ProtoLabel(), describe(e))
			if e.Owned() {
				fmt.Printf("  process   %s (pid %d, user %s)\n", e.Process, e.PID, e.User)
				if e.Cmdline != "" {
					fmt.Printf("  command   %s\n", e.Cmdline)
				}
			} else {
				fmt.Printf("  process   hidden (owned by %s; %s)\n", e.User, scanner.ElevateHint)
			}
			fmt.Printf("  listening %s (%s), %d active connection(s)\n", e.Local(), e.Exposure(), e.Connections)
			if e.Owned() {
				fmt.Printf("  free it   kill %d\n", e.PID)
			}
		}
	}
	return code
}

func describe(e scanner.Entry) string {
	if e.Service == "" {
		return e.Category.String()
	}
	return e.Service + " [" + e.Category.String() + "]"
}

func printTable(es []scanner.Entry, all bool) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if all {
		fmt.Fprintln(tw, "PORT\tPROTO\tADDRESS\tREMOTE\tSTATE\tPID\tPROCESS\tUSER\tSERVICE\tCATEGORY")
	} else {
		fmt.Fprintln(tw, "PORT\tPROTO\tADDRESS\tPID\tPROCESS\tUSER\tSERVICE\tCATEGORY")
	}
	for _, e := range es {
		pid, proc := "-", "-"
		if e.Owned() {
			pid, proc = strconv.Itoa(e.PID), e.Process
		}
		svc := e.Service
		if svc == "" {
			svc = "-"
		}
		if all {
			rem := e.Remote()
			if rem == "" {
				rem = "-"
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", e.LocalPort, e.ProtoLabel(), e.LocalAddr, rem, e.State, pid, proc, e.User, svc, e.Category)
		} else {
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", e.LocalPort, e.ProtoLabel(), e.LocalAddr, pid, proc, e.User, svc, e.Category)
		}
	}
	tw.Flush()
}

// currentVersion is the version stamped in by GoReleaser, or, for
// `go install …@vX.Y.Z` builds, the module version from the build info.
func currentVersion() string {
	if version != "dev" {
		return strings.TrimPrefix(version, "v")
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return version
}

func runUpdate(cur string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	fmt.Println("Checking for updates…")
	rel, err := update.LatestRelease(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "whichport:", err)
		return 1
	}
	if update.IsRelease(cur) {
		if !update.Newer(rel.Tag, cur) {
			fmt.Printf("whichport v%s is already the latest version.\n", cur)
			return 0
		}
		fmt.Printf("Updating whichport v%s → %s\n", cur, rel.Tag)
	} else {
		fmt.Printf("This is a development build (%s); installing the latest release, %s.\n", cur, rel.Tag)
	}

	path, err := update.Apply(ctx, rel, func(s string) { fmt.Println("  " + s) })
	if err != nil {
		fmt.Fprintln(os.Stderr, "whichport: update failed:", err)
		return 1
	}
	fmt.Printf("✓ Updated %s to %s\n", path, rel.Tag)
	return 0
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}
