// Package scanner discovers sockets on the local machine and attributes them
// to the processes, services and categories that own them.
package scanner

import (
	"sort"
	"strconv"
	"strings"
)

// Entry is one socket bound on this machine.
type Entry struct {
	Proto      string `json:"proto"` // tcp, tcp6, udp, udp6
	LocalAddr  string `json:"local_addr"`
	LocalPort  int    `json:"local_port"`
	RemoteAddr string `json:"remote_addr,omitempty"`
	RemotePort int    `json:"remote_port,omitempty"`
	State      string `json:"state"`

	PID     int    `json:"pid,omitempty"`
	Process string `json:"process,omitempty"`
	Cmdline string `json:"cmdline,omitempty"`
	Exe     string `json:"exe,omitempty"`
	User    string `json:"user,omitempty"`
	UID     int    `json:"uid"`

	Service     string   `json:"service,omitempty"` // human name, e.g. "PostgreSQL"
	Category    Category `json:"category"`
	Reason      string   `json:"reason,omitempty"` // why it got this category
	InContainer bool     `json:"in_container,omitempty"`
	// DualStack is set when one listener covers both IPv4 and IPv6
	// (e.g. 0.0.0.0 and ::), merged into a single entry.
	DualStack bool `json:"dual_stack,omitempty"`

	// Connections is the number of established connections to this
	// listening port (only meaningful for listeners).
	Connections int `json:"connections"`

	inode uint64
}

// Listening reports whether the entry is a listener (TCP LISTEN or an
// unconnected bound UDP socket).
func (e Entry) Listening() bool { return e.State == "LISTEN" || e.State == "UNCONN" }

// ProtoLabel is the protocol for display: "tcp", "udp6", or "tcp4+6" for a
// merged dual-stack listener.
func (e Entry) ProtoLabel() string {
	if e.DualStack {
		return strings.TrimSuffix(e.Proto, "6") + "4+6"
	}
	return e.Proto
}

// Owned reports whether the owning process could be resolved.
func (e Entry) Owned() bool { return e.PID > 0 }

// Local returns "addr:port" with IPv6 addresses bracketed.
func (e Entry) Local() string { return joinHostPort(e.LocalAddr, e.LocalPort) }

// Remote returns the remote "addr:port", or "" for listeners.
func (e Entry) Remote() string {
	if e.Listening() {
		return ""
	}
	return joinHostPort(e.RemoteAddr, e.RemotePort)
}

// Exposure describes who can reach a listener.
func (e Entry) Exposure() string {
	switch e.LocalAddr {
	case "0.0.0.0", "::", "*":
		return "all interfaces"
	case "127.0.0.1", "::1", "localhost":
		return "localhost only"
	}
	if len(e.LocalAddr) > 4 && e.LocalAddr[:4] == "127." {
		return "localhost only"
	}
	return "interface " + e.LocalAddr
}

func joinHostPort(h string, p int) string {
	for i := 0; i < len(h); i++ {
		if h[i] == ':' {
			return "[" + h + "]:" + strconv.Itoa(p)
		}
	}
	return h + ":" + strconv.Itoa(p)
}

// Result is a complete scan.
type Result struct {
	Entries []Entry
	// Partial is true when some sockets could not be attributed to a
	// process, usually because we lack permission (not running as root).
	Partial bool
}

// Options controls what Scan returns.
type Options struct {
	All bool // include established/other non-listening sockets
}

// Scan inspects the machine and returns classified sockets, sorted by port.
func Scan(opts Options) (Result, error) {
	raw, err := scanPlatform()
	if err != nil {
		return Result{}, err
	}

	// Count established connections per local port so listeners can show
	// how busy they are.
	conns := map[int]int{}
	for _, e := range raw {
		if e.State == "ESTABLISHED" {
			conns[e.LocalPort]++
		}
	}

	res := Result{}
	seen := map[string]bool{}
	for _, e := range raw {
		if !opts.All && !e.Listening() {
			continue
		}
		// Dual-stack and SO_REUSEPORT listeners show up several times with
		// identical keys; collapse them.
		key := e.Proto + "|" + e.Local() + "|" + e.Remote() + "|" + e.State + "|" + strconv.Itoa(e.PID)
		if seen[key] {
			continue
		}
		seen[key] = true
		if e.Listening() {
			e.Connections = conns[e.LocalPort]
			e.RemoteAddr, e.RemotePort = "", 0
		}
		classify(&e)
		if !e.Owned() {
			res.Partial = true
		}
		res.Entries = append(res.Entries, e)
	}
	res.Entries = mergeDualStack(res.Entries)
	SortBy(res.Entries, SortPort)
	return res, nil
}

// mergeDualStack folds an IPv6 listener into its IPv4 twin when both are
// owned by the same process and bound to the equivalent address
// (0.0.0.0 + :: or 127.0.0.1 + ::1).
func mergeDualStack(es []Entry) []Entry {
	twin := map[string]string{"0.0.0.0": "::", "127.0.0.1": "::1"}
	key := func(e Entry, addr string) string {
		return e.Proto + "|" + addr + "|" + strconv.Itoa(e.LocalPort) + "|" + strconv.Itoa(e.PID) + "|" + strconv.Itoa(e.UID) + "|" + e.State
	}
	v6 := map[string]int{}
	for i, e := range es {
		if e.Listening() && strings.HasSuffix(e.Proto, "6") {
			v6[key(e, e.LocalAddr)] = i
		}
	}
	drop := map[int]bool{}
	for i := range es {
		e := &es[i]
		t, ok := twin[e.LocalAddr]
		if !ok || !e.Listening() || strings.HasSuffix(e.Proto, "6") {
			continue
		}
		probe := *e
		probe.Proto += "6"
		if j, ok := v6[key(probe, t)]; ok && !drop[j] {
			e.DualStack = true
			drop[j] = true
		}
	}
	out := es[:0]
	for i, e := range es {
		if !drop[i] {
			out = append(out, e)
		}
	}
	return out
}

// SortKey selects an ordering for entries.
type SortKey int

const (
	SortPort SortKey = iota
	SortProcess
	SortCategory
	SortPID
	sortKeyCount
)

func (k SortKey) String() string {
	return [...]string{"port", "process", "category", "pid"}[k]
}

// Next cycles to the following sort key.
func (k SortKey) Next() SortKey { return (k + 1) % sortKeyCount }

// SortBy sorts entries in place, with port then protocol as tie-breakers.
func SortBy(es []Entry, k SortKey) {
	sort.SliceStable(es, func(i, j int) bool {
		a, b := es[i], es[j]
		switch k {
		case SortProcess:
			if a.Process != b.Process {
				if a.Process == "" || b.Process == "" {
					return b.Process == ""
				}
				return a.Process < b.Process
			}
		case SortCategory:
			if a.Category != b.Category {
				return a.Category < b.Category
			}
		case SortPID:
			if a.PID != b.PID {
				return a.PID < b.PID
			}
		}
		if a.LocalPort != b.LocalPort {
			return a.LocalPort < b.LocalPort
		}
		return a.Proto < b.Proto
	})
}
