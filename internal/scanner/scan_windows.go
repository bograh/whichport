//go:build windows

package scanner

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
)

// On Windows we parse `netstat -ano` and resolve PIDs to executables with
// QueryFullProcessImageName (falling back to tasklist for protected
// processes).
func scanPlatform() ([]Entry, error) {
	out, err := exec.Command("netstat", "-ano").Output()
	if err != nil {
		return nil, fmt.Errorf("running netstat: %w", err)
	}

	names := tasklistNames()
	exes := map[int]string{}

	var entries []Entry
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 4 {
			continue
		}
		proto := strings.ToLower(f[0])
		if proto != "tcp" && proto != "udp" {
			continue
		}
		var state, pidStr string
		if proto == "tcp" {
			if len(f) < 5 {
				continue
			}
			state, pidStr = normState(f[3]), f[4]
		} else {
			pidStr = f[3]
			if f[2] == "*:*" {
				state = "UNCONN"
			} else {
				state = "ESTABLISHED"
			}
		}
		la, lp := splitWinAddr(f[1])
		ra, rp := splitWinAddr(f[2])
		if strings.Contains(la, ":") {
			proto += "6"
		}
		pid, _ := strconv.Atoi(pidStr)
		e := Entry{Proto: proto, LocalAddr: la, LocalPort: lp, RemoteAddr: ra, RemotePort: rp, State: state, PID: pid, UID: -1}

		switch pid {
		case 0:
			e.Process = "System Idle"
		case 4:
			e.Process = "System"
		default:
			if _, ok := exes[pid]; !ok {
				exes[pid] = imagePath(pid)
			}
			e.Exe = exes[pid]
			name := names[pid]
			if name == "" && e.Exe != "" {
				name = filepath.Base(e.Exe)
			}
			e.Process = strings.TrimSuffix(name, filepath.Ext(name))
			e.Cmdline = e.Exe
		}
		entries = append(entries, e)
	}
	return entries, sc.Err()
}

func normState(s string) string {
	switch strings.ToUpper(s) {
	case "LISTENING":
		return "LISTEN"
	case "SYN_RECEIVED":
		return "SYN_RECV"
	case "FIN_WAIT_1":
		return "FIN_WAIT1"
	case "FIN_WAIT_2":
		return "FIN_WAIT2"
	}
	return strings.ToUpper(s)
}

func splitWinAddr(s string) (string, int) {
	if s == "*:*" {
		return "", 0
	}
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return s, 0
	}
	host := strings.Trim(s[:i], "[]")
	if j := strings.Index(host, "%"); j >= 0 {
		host = host[:j] // strip IPv6 zone
	}
	p, _ := strconv.Atoi(s[i+1:])
	return host, p
}

func tasklistNames() map[int]string {
	names := map[int]string{}
	out, err := exec.Command("tasklist", "/fo", "csv", "/nh").Output()
	if err != nil {
		return names
	}
	r := csv.NewReader(bytes.NewReader(out))
	r.FieldsPerRecord = -1
	recs, _ := r.ReadAll()
	for _, rec := range recs {
		if len(rec) < 2 {
			continue
		}
		if pid, err := strconv.Atoi(rec[1]); err == nil {
			names[pid] = rec[0]
		}
	}
	return names
}

func imagePath(pid int) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
