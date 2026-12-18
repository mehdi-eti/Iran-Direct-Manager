# Troubleshooting

- If Windows reports a VPN conflict, disconnect the listed adapter using its own application before starting Iran Direct Manager.
- If an enabled country is missing data, download it under Country Routing and retry.
- If a profile lacks resolvers, choose a DNS mode before starting.
- If TUN starts but requests fail, check WireGuard endpoint reachability, peer AllowedIPs and resolver reachability. Start status does not establish a WireGuard handshake.
- If the pipe is inaccessible, use the Windows account that installed the program and check that the Iran Direct Manager service is running.
- If routing fails after an update, stop routing explicitly and review Activity Logs and Network Diagnostics.
