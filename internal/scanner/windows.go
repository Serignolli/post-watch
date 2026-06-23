//go:build windows

package scanner

import (
	"fmt"
	"strings"
)

type windowsScanner struct{}

func newScanner() Scanner { return &windowsScanner{} }

func (w *windowsScanner) Scan() []PortEntry {
	pidNames := w.loadProcessNames()
	var result []PortEntry

	for _, line := range runCommand("netstat", "-ano") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "TCP") && !strings.HasPrefix(line, "UDP") {
			continue
		}
		cols := strings.Fields(line)
		tcp := strings.HasPrefix(cols[0], "TCP")
		if tcp && len(cols) < 5 {
			continue
		}
		if !tcp && len(cols) < 4 {
			continue
		}

		proto := cols[0]
		localHost, localPort := splitHostPort(cols[1])
		remoteHost, remotePortStr := splitHostPort(cols[2])
		state, pidStr := "", ""
		if tcp {
			state = cols[3]
			pidStr = cols[4]
		} else {
			pidStr = cols[3]
		}

		pid := parseInt64Ptr(pidStr)
		procName := "?"
		if pid != nil {
			if name, ok := pidNames[*pid]; ok {
				procName = name
			}
		}

		result = append(result, PortEntry{
			Protocol:      proto,
			LocalAddress:  localHost,
			LocalPort:     parseInt(localPort),
			RemoteAddress: remoteHost,
			RemotePort:    parseIntPtr(remotePortStr),
			State:         state,
			PID:           pid,
			ProcessName:   procName,
			Exposed:       isExposed(localHost),
		})
	}
	return result
}

func (w *windowsScanner) Kill(pid int64) bool {
	return runForExit("taskkill", "/F", "/PID", fmt.Sprintf("%d", pid)) == 0
}

func (w *windowsScanner) loadProcessNames() map[int64]string {
	m := make(map[int64]string)
	for _, line := range runCommand("tasklist", "/FO", "CSV", "/NH") {
		// "chrome.exe","1234","Console","1","100,456 K"
		parts := strings.Split(line, "\",\"")
		if len(parts) < 2 {
			continue
		}
		name := strings.TrimPrefix(parts[0], "\"")
		pid := parseInt64Ptr(parts[1])
		if pid != nil {
			m[*pid] = name
		}
	}
	return m
}
