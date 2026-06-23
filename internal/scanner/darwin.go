//go:build darwin

package scanner

import (
	"fmt"
	"strings"
)

type darwinScanner struct{}

func newScanner() Scanner { return &darwinScanner{} }

func (d *darwinScanner) Scan() []PortEntry {
	var result []PortEntry
	for _, line := range runCommand("lsof", "-i", "-P", "-n") {
		if strings.HasPrefix(line, "COMMAND") || strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Fields(line)
		if len(cols) < 9 {
			continue
		}

		procName := cols[0]
		pid := parseInt64Ptr(cols[1])
		proto := strings.ToUpper(cols[7])
		nameCol := cols[8]

		localPart, remotePart := nameCol, ""
		if idx := strings.Index(nameCol, "->"); idx >= 0 {
			localPart = nameCol[:idx]
			remotePart = nameCol[idx+2:]
		}

		state := ""
		if len(cols) >= 10 && strings.HasPrefix(cols[9], "(") {
			state = strings.Trim(cols[9], "()")
		}

		localHost, localPort := splitHostPort(localPart)
		remoteHost, remotePortStr := splitHostPort(remotePart)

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

func (d *darwinScanner) Kill(pid int64) bool {
	return runForExit("kill", "-9", fmt.Sprintf("%d", pid)) == 0
}
