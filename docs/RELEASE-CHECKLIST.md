# Windows release checklist

- [x] Inspect the workspace and host without changing existing routing.
- [x] Define the rule, storage, IPC, and engine boundaries.
- [x] Implement the backend APIs and desktop navigation.
- [x] Pass the Go and React test suites.
- [x] Build the x64 desktop, service, installer, and portable package.
- [x] Verify the packaged dashboard opens on Windows 11.
- [x] Corroborate and parse both Iran IP datasets against the live sources.
- [x] Scan patched desktop and service binaries and audit production frontend dependencies.
- [ ] Validate signed Windows distribution on Windows 10 and 11.
- [ ] Install and uninstall in an isolated VM.
- [ ] Verify traffic through a controlled dual-stack WireGuard peer, including Direct, VPN, Block, and DNS policy.
- [ ] Verify unexpected termination, network changes, and suspend/resume in the same environment.
- [ ] Add independent leak observation and peer handshake telemetry; validate traffic counters against a controlled peer.
