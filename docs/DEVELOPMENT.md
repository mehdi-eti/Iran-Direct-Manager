# Development

Build on Windows x64 using Go 1.27.5 or later, Node 24, pnpm 12, and NSIS. From the repository root, install frontend dependencies with pnpm, run the frontend tests and build, then run Go tests with the with_gvisor build tag.

```powershell
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend test
pnpm --dir frontend build
go test -tags 'with_gvisor,with_wireguard,with_quic' ./...
.\scripts\build-windows.ps1
.\scripts\smoke-desktop.ps1
```

The tests use temporary SQLite databases, simulated runtime control, parsed sing-box configuration, and a mocked frontend binding. They do not create TUN routes. Perform live checks in an isolated Windows VM with a controlled WireGuard peer. Check Windows 10 and 11 separately, IPv4 and IPv6 egress, domain precedence, DNS privacy, resume, and uninstallation.

Set `IDM_TEST_LIVE_GEOIP=1` in the test process to exercise the actual IPdeny and RIPEstat sources. The desktop smoke test uses a temporary application profile and checks the offline dashboard through Windows UI Automation.
