//go:build linux

package scanner

import (
	"fmt"
	"regexp"
	"strings"
)

type linuxScanner struct{}

func newScanner() Scanner { return &linuxScanner{} }

var procRe = regexp.MustCompile(`\(\("([^"]+)",pid=(\d+)`)

func (l *linuxScanner) Scan() []PortEntry {
	var result []PortEntry
	for _, line := range runCommand("ss", "-tulpanH") {
		cols := strings.Fields(line)
		if len(cols) < 5 {
			continue
		}
		proto := strings.ToUpper(cols[0])
		state := ""
		if proto != "UDP" {
			state = cols[1]
		}
		localHost, localPort := splitHostPort(cols[4])
		localHost = strings.Trim(localHost, "[]")

		remoteHost, remotePortStr := "", ""
		if len(cols) > 5 {
			remoteHost, remotePortStr = splitHostPort(cols[5])
		}

		var pid *int64
		procName := "?"
		if m := procRe.FindStringSubmatch(line); m != nil {
			procName = m[1]
			pid = parseInt64Ptr(m[2])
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

func (l *linuxScanner) Kill(pid int64) bool {
	return runForExit("kill", "-9", fmt.Sprintf("%d", pid)) == 0
}
