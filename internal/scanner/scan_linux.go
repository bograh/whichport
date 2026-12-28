//go:build linux

package scanner

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

// On Linux we read the kernel's socket tables directly from /proc instead of
// shelling out, then map socket inodes to processes via /proc/<pid>/fd.

var tcpStates = map[string]string{
	"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV", "04": "FIN_WAIT1",
	"05": "FIN_WAIT2", "06": "TIME_WAIT", "07": "CLOSE", "08": "CLOSE_WAIT",
	"09": "LAST_ACK", "0A": "LISTEN", "0B": "CLOSING",
}

type procInfo struct {
	pid         int
	name, cmd   string
	exe         string
	inContainer bool
}

func scanPlatform() ([]Entry, error) {
	var entries []Entry
	found := false
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		es, err := readProcNet(proto)
		if err != nil {
			continue // e.g. IPv6 disabled
		}
		found = true
		entries = append(entries, es...)
	}
	if !found {
		return nil, fmt.Errorf("could not read /proc/net socket tables")
	}

	owners := socketOwners()
	users := map[int]string{}
	for i := range entries {
		e := &entries[i]
		if p, ok := owners[e.inode]; ok {
			e.PID, e.Process, e.Cmdline, e.Exe, e.InContainer = p.pid, p.name, p.cmd, p.exe, p.inContainer
		}
		if _, ok := users[e.UID]; !ok {
			users[e.UID] = lookupUser(e.UID)
		}
		e.User = users[e.UID]
	}
	return entries, nil
}

func readProcNet(proto string) ([]Entry, error) {
	f, err := os.Open("/proc/net/" + proto)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	isUDP := strings.HasPrefix(proto, "udp")
	var out []Entry
	sc := bufio.NewScanner(f)
	sc.Scan() // header
	for sc.Scan() {
		fl := strings.Fields(sc.Text())
		if len(fl) < 10 {
			continue
		}
		la, lp, err1 := parseAddr(fl[1])
		ra, rp, err2 := parseAddr(fl[2])
		if err1 != nil || err2 != nil {
			continue
		}
		state := tcpStates[fl[3]]
		if isUDP {
			// UDP has no real states; 07 means bound but unconnected.
			if fl[3] == "07" {
				state = "UNCONN"
			} else {
				state = "ESTABLISHED"
			}
		}
		uid, _ := strconv.Atoi(fl[7])
		inode, _ := strconv.ParseUint(fl[9], 10, 64)
		out = append(out, Entry{
			Proto: proto, LocalAddr: la, LocalPort: lp,
			RemoteAddr: ra, RemotePort: rp, State: state,
			UID: uid, inode: inode,
		})
	}
	return out, sc.Err()
}

// parseAddr decodes "0100007F:1F90" (little-endian 32-bit words) into an IP
// string and port.
func parseAddr(s string) (string, int, error) {
	host, port, ok := strings.Cut(s, ":")
	if !ok {
		return "", 0, fmt.Errorf("bad address %q", s)
	}
	p, err := strconv.ParseUint(port, 16, 16)
	if err != nil {
		return "", 0, err
	}
	b, err := hex.DecodeString(host)
	if err != nil || (len(b) != 4 && len(b) != 16) {
		return "", 0, fmt.Errorf("bad host %q", host)
	}
	for i := 0; i < len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	ip := net.IP(b)
	if v4 := ip.To4(); v4 != nil && len(b) == 16 && !ip.Equal(net.IPv6zero) && !ip.Equal(net.IPv6loopback) {
		ip = v4 // IPv4-mapped IPv6 address
	}
	return ip.String(), int(p), nil
}

// socketOwners maps socket inode -> owning process by scanning every
// /proc/<pid>/fd. Processes we lack permission for are silently skipped.
func socketOwners() map[uint64]procInfo {
	owners := map[uint64]procInfo{}
	dirs, _ := os.ReadDir("/proc")
	for _, d := range dirs {
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		base := filepath.Join("/proc", d.Name())
		fds, err := os.ReadDir(filepath.Join(base, "fd"))
		if err != nil {
			continue
		}
		var info *procInfo
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(base, "fd", fd.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") {
				continue
			}
			inode, err := strconv.ParseUint(link[8:len(link)-1], 10, 64)
			if err != nil {
				continue
			}
			if _, taken := owners[inode]; taken {
				continue // keep the first (usually parent) owner
			}
			if info == nil {
				info = loadProc(pid, base)
			}
			owners[inode] = *info
		}
	}
	return owners
}

func loadProc(pid int, base string) *procInfo {
	p := &procInfo{pid: pid}
	if b, err := os.ReadFile(filepath.Join(base, "comm")); err == nil {
		p.name = strings.TrimSpace(string(b))
	}
	if b, err := os.ReadFile(filepath.Join(base, "cmdline")); err == nil {
		p.cmd = strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " "))
	}
	p.exe, _ = os.Readlink(filepath.Join(base, "exe"))
	// comm is truncated to 15 chars; prefer the executable's name if longer.
	if eb := filepath.Base(p.exe); len(p.name) == 15 && strings.HasPrefix(eb, p.name) {
		p.name = eb
	}
	if b, err := os.ReadFile(filepath.Join(base, "cgroup")); err == nil {
		s := string(b)
		p.inContainer = strings.Contains(s, "docker") || strings.Contains(s, "containerd") ||
			strings.Contains(s, "kubepods") || strings.Contains(s, "libpod")
	}
	return p
}

func lookupUser(uid int) string {
	if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
		return u.Username
	}
	return strconv.Itoa(uid)
}
