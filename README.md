# PortWatch

Local port and process viewer. Runs the native OS command (`netstat` on Windows,
`ss` on Linux, `lsof` on macOS), cross-references port → PID → process name, and
serves a filterable table at `http://localhost:8090`. Includes one-click process kill
with confirmation.

No Java, no runtime dependencies — a single self-contained binary.

## Download

Grab the latest binary for your OS from the [Releases](../../releases) page:

| Platform | File |
|---|---|
| Windows (x64) | `portwatch-windows-amd64.exe` |
| Linux (x64) | `portwatch-linux-amd64` |
| macOS (Intel) | `portwatch-darwin-amd64` |
| macOS (Apple Silicon) | `portwatch-darwin-arm64` |

Run it and a browser tab opens automatically at `http://127.0.0.1:8090`.

## Build from source

```bash
git clone https://github.com/Serignolli/port-watch
cd port-watch
go build -o portwatch .
./portwatch
```

Requires Go 1.22+. No external dependencies — pure stdlib.

## Permissions

| OS | Notes |
|---|---|
| Windows | Run as Administrator to see process names owned by other users. Without admin, some names show as `?` and kill may fail. |
| Linux | Run with `sudo` so `ss` can report PID/name for all processes. |
| macOS | Run with `sudo` so `lsof` can see processes from other users. |

## API

| Method | Path | Description |
|---|---|---|
| GET | `/api/ports` | List of ports/connections |
| GET | `/api/os` | Detected OS |
| POST | `/api/kill/{pid}` | Terminate the process owning the PID |

## Security

- The server only listens on loopback (`127.0.0.1`). No port is exposed on the network.
- Addresses bound to `0.0.0.0` / `::` are flagged as **exposed** — those are the ones to watch.
- No remote scanning (no nmap-style probing): the tool only reports the state of your own host.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT — see [LICENSE](LICENSE).

---

Open source project originally created by [Gabriel Serignolli](https://github.com/Serignolli).
