//go:build !linux && !windows

package scanner

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// On macOS and the BSDs we rely on lsof's machine-readable output.
//
//	lsof -nP -iTCP -iUDP -FpcuLPnT
//
// emits one field per line: p<pid>, c<command>, u<uid>, L<login>, then per
// file: f<fd>, P<proto>, n<name>, T<tcp info such as TST=LISTEN>.
func scanPlatform() ([]Entry, error) {
	path, err := exec.LookPath("lsof")
	if err != nil {
		return nil, fmt.Errorf("lsof not found in PATH: %w", err)
	}
	out, err := exec.Command(path, "-nP", "-iTCP", "-iUDP", "-FpcuLPnT").Output()
	if err != nil && len(out) == 0 {
		return nil, fmt.Errorf("running lsof: %w", err)
	}

	var (
		entries []Entry
		cur     Entry // process-level fields
		file    *Entry
		cmds    = map[int]string{}
	)
	flush := func() {
		if file != nil && file.LocalPort > 0 {
			if file.State == "" {
				if file.RemoteAddr == "" {
					file.State = "UNCONN"
				} else {
					file.State = "ESTABLISHED"
				}
			}
			entries = append(entries, *file)
		}
		file = nil
	}

	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		v := line[1:]
		switch line[0] {
		case 'p':
			flush()
			cur = Entry{}
			cur.PID, _ = strconv.Atoi(v)
		case 'c':
			cur.Process = v
		case 'u':
			cur.UID, _ = strconv.Atoi(v)
		case 'L':
			cur.User = v
		case 'f':
			flush()
			e := cur
			file = &e
		case 'P':
			if file != nil {
				file.Proto = strings.ToLower(v)
			}
		case 'n':
			if file != nil {
				parseLsofName(file, v)
			}
		case 'T':
			if file != nil && strings.HasPrefix(v, "ST=") {
				file.State = v[3:]
			}
		}
	}
	flush()

	for i := range entries {
		e := &entries[i]
		if strings.Contains(e.LocalAddr, ":") {
			e.Proto += "6"
		}
		if _, ok := cmds[e.PID]; !ok {
			b, _ := exec.Command("ps", "-o", "command=", "-p", strconv.Itoa(e.PID)).Output()
			cmds[e.PID] = strings.TrimSpace(string(b))
		}
		e.Cmdline = cmds[e.PID]
		if f := strings.Fields(e.Cmdline); len(f) > 0 {
			e.Exe = f[0]
		}
	}
	return entries, nil
}

// parseLsofName handles "127.0.0.1:8080", "*:53", "[::1]:5432" and
// "10.0.0.2:5000->10.0.0.3:60123".
func parseLsofName(e *Entry, name string) {
	local, remote, _ := strings.Cut(name, "->")
	e.LocalAddr, e.LocalPort = splitHostPort(local)
	if remote != "" {
		e.RemoteAddr, e.RemotePort = splitHostPort(remote)
	}
}

func splitHostPort(s string) (string, int) {
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return s, 0
	}
	host := strings.Trim(s[:i], "[]")
	if host == "*" {
		host = "0.0.0.0"
	}
	p, _ := strconv.Atoi(s[i+1:])
	return host, p
}
