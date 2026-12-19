# Iran Direct Manager 0.1.0

The Windows x64 release includes a Wails desktop application, a Windows service, an NSIS installer with uninstaller, and a portable ZIP. React assets are embedded in the desktop executable. The installed desktop reaches the Go/Echo service through a named pipe authenticated by Windows. The portable application hosts the same controller in its own process.

The controller embeds sing-box 1.14.10 and uses a userspace WireGuard endpoint, a Windows TUN interface, and deterministic Direct, VPN, and Block policies. The default configuration uses Direct for corroborated Iran allocations and VPN as its fallback. SQLite stores rules and application state, and Windows DPAPI encrypts keys under the serving Windows identity.

The desktop supports rule editing, bulk actions, validation and overlap previews, JSON and CSV import and export, country updates, WireGuard profile import and selection, DNS configuration, route predictions, logs, configuration backup and restore, and English and Persian navigation.

## Verification

- Go tests cover rule precedence, IDNA, IPv4 and IPv6 matching, country prefix validation, protected WireGuard import, SQLite persistence, Echo requests, generated sing-box configuration, and rollback.
- Five React tests cover IPv6 rule creation, editing priorities and actions, delete confirmation, validation errors, and recovery after a local service error.
- The portable Windows 11 smoke test observes the offline dashboard through UI Automation.
- The live country-data test corroborated 1,747 IPv4 prefixes and 572 IPv6 prefixes for Iran.
- The final desktop and service binaries use Go 1.27.5. The Go vulnerability scanner found no known vulnerabilities in either binary, and the production frontend dependency audit found no known vulnerabilities.
- Package checksums and the complete portable file list are verified during release validation.

## Release limits

This is an unsigned release candidate. Isolated verification remains open for service installation and removal, Windows 10, live IPv4 and IPv6 egress through a controlled WireGuard peer, DNS leak behavior, and suspend/resume. The test account lacked Hyper-V access and its host carried an active WireGuard tunnel.

Handshake state and leak observations are shown as unavailable or unobserved. Engine-routed traffic counters are recorded by route and local calendar day. Diagnostics report the first matching policy and its predicted action. WireGuard profile selection uses profiles explicitly imported into the application. Engine policy changes that affect generated configuration use a validated restart with rollback. Brief routing interruption is possible while replacing the TUN. Configuration backups contain rules, DNS configuration, and preferences. Keep the original .conf files for profile recovery.
