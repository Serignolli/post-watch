package scanner

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func splitHostPort(hostPort string) (host, port string) {
	idx := strings.LastIndex(hostPort, ":")
	if idx < 0 {
		return hostPort, ""
	}
	return hostPort[:idx], hostPort[idx+1:]
}

func isExposed(host string) bool {
	h := strings.Trim(host, "[]")
	return h == "0.0.0.0" || h == "*" || h == "::" || h == ""
}

func parseInt(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func parseIntPtr(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" || s == "*" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &n
}

func parseInt64Ptr(s string) *int64 {
	s = strings.TrimSpace(s)
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

func runCommand(name string, args ...string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if len(out) == 0 {
		return nil
	}
	raw := strings.ReplaceAll(string(out), "\r\n", "\n")
	var lines []string
	for _, l := range strings.Split(raw, "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func runForExit(name string, args ...string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, name, args...).Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		return -1
	}
	return 0
}
