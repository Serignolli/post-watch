# Contributing

Contributions are welcome! Here's how to get started:

## Prerequisites

- Go 1.22+

## Build locally

```bash
go build -o portwatch .
./portwatch          # Linux/macOS
portwatch.exe        # Windows
```

## Project layout

```
main.go                   # entry point: HTTP server + browser open
internal/scanner/
  scanner.go              # PortEntry struct + Scanner interface
  helpers.go              # shared utilities (command runner, parsers)
  windows.go              # Windows adapter (netstat + tasklist)
  linux.go                # Linux adapter (ss)
  darwin.go               # macOS adapter (lsof)
web/
  handler.go              # HTTP routes
  static/index.html       # embedded UI
.github/workflows/
  release.yml             # builds binaries on tag push
```

## Adding a feature

1. Fork and create a branch (`git checkout -b feat/my-feature`)
2. Make your changes
3. Test on your OS: `go build . && ./portwatch`
4. Open a pull request

## OS-specific files

Each scanner file uses a build tag (`//go:build windows`, etc.). Changes to
parsing logic for one OS should not affect the others.

## Reporting bugs

Open an issue and include your OS, Go version, and the relevant command output
(e.g., `netstat -ano` on Windows, `ss -tulpanH` on Linux).
