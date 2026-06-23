package scanner

// PortEntry is one row from the port scan.
type PortEntry struct {
	Protocol      string `json:"protocol"`
	LocalAddress  string `json:"localAddress"`
	LocalPort     int    `json:"localPort"`
	RemoteAddress string `json:"remoteAddress"`
	RemotePort    *int   `json:"remotePort"`
	State         string `json:"state"`
	PID           *int64 `json:"pid"`
	ProcessName   string `json:"processName"`
	Exposed       bool   `json:"exposed"`
}

// Scanner scans ports on the local machine.
type Scanner interface {
	Scan() []PortEntry
	Kill(pid int64) bool
}

// New returns the OS-appropriate scanner.
func New() Scanner {
	return newScanner()
}
