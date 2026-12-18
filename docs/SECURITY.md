# Security

The GUI does not need elevation for an installed service. The service resides under Program Files and uses local OS access controls on the named pipe. It limits JSON request sizes, rejects foreign origins, uses bounded timeouts, disables WebView2 browser-network access through content security policy, and verifies the service PID. The API does not include raw WireGuard keys, and engine logs are disabled to avoid exposing configuration details. DPAPI protects private and preshared keys at rest.

Competing VPN adapters are checked before starting. Windows Firewall and existing WireGuard settings are left under Windows and WireGuard control. A TUN restart may interrupt connectivity or allow fallback to the preexisting Windows network configuration. Use a disposable VM and a controlled peer when evaluating fail-closed behavior.
