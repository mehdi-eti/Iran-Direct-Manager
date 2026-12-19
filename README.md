# Iran Direct Manager

[فارسی](README.fa.md)

Manage Windows network routing with **WireGuard** and **sing-box**. Choose whether traffic for a domain, IP address, network range, or country uses a VPN, connects directly, or is blocked.

![Iran Direct Manager dashboard](docs/images/dashboard.png)

## Default policy

| Destination | Initial route |
| --- | --- |
| Identified Iranian IP ranges | Direct |
| Other and unknown destinations | VPN |
| Domain or IP with a custom rule | Matching enabled rule |

Download the Iran country database in **Country Routing** before starting the routing engine. Rules and the default route can be changed in the application.

## Features

- Route exact domains, domain suffixes, keywords, IPv4 and IPv6 addresses, CIDR ranges, and countries.
- Choose **Direct**, **VPN**, or **Block** and set a priority for each rule.
- Search and filter rules, enable or disable them in bulk, and import or export JSON and CSV files.
- Import WireGuard configuration files and protect private keys at rest using Windows DPAPI.
- Configure DNS, update country databases, and inspect predicted routing decisions.
- Use English or Persian, review activity logs, and back up rules and settings.

![Routing rules page](docs/images/routing-rules.png)

## Requirements

- 64-bit Windows 10 or 11
- Microsoft Edge WebView2 Runtime
- A WireGuard configuration file with one `Interface` and one `Peer`
- Administrator access to install the service or start the TUN interface in portable mode
- Internet access to download country data

Go and Node.js are not required to run the installed or portable application.

## Installation and first launch

### Installer

1. Run `IranDirectManager-Setup-x64.exe` from the `dist` directory and follow the setup steps.
2. Open the application from the Start menu. The installed service can continue routing after the window closes.
3. Select **Stop routing** when you want to stop the routing engine.

### Portable package

1. Extract `IranDirectManager-Portable-x64.zip`.
2. Keep the extracted files together, including `portable.flag` and `wintun.dll` alongside the executable.
3. Right-click `IranDirectManager.exe` and select **Run as administrator**.

Closing or minimizing the window keeps the application in the Windows notification area. Right-click its icon to reopen the window, control routing, or exit. Exiting the portable application stops its routing session; exiting the installed desktop leaves the Windows service running. Previously built packages may not include recent changes in the source tree.

## Connect WireGuard

1. Open **WireGuard** and select your `.conf` file.
2. Check the profile name and select **Import profile**.
3. In **Country Routing**, select `IR` and choose **Download country data**.
4. Review **DNS Settings**. The default uses the DNS server in the WireGuard profile. If the profile has no DNS server, select an appropriate DNS mode and server.
5. Disconnect any active VPN tunnel that conflicts with the new connection.
6. Select **Start routing** on the dashboard.

Importing a profile leaves the original WireGuard configuration unchanged. Keep your original `.conf` file for profile recovery.

## Create a routing rule

Open **Routing Rules**, select **Create rule**, and enter the rule type, match value, action, and priority. Select **Save rule** to apply it.

![Create rule dialog](docs/images/create-rule.png)

| Example | Type | Action |
| --- | --- | --- |
| `example.com` | Exact domain | Direct |
| `bank.ir` | Exact domain | VPN |
| `*.example.com` | Domain suffix | Direct |
| `8.8.8.8` | IP address | Direct |
| `2001:db8::/32` | CIDR range | VPN |

Rules are evaluated in this order: exact IP, CIDR, exact domain, suffix, keyword, country, then the default route. Higher numeric priority wins within the same type. **Network Diagnostics** displays the matching rule and predicted route.

## DNS and domain routing

The engine identifies domains using available connection metadata, including HTTP hostnames and TLS or QUIC server names. When an application hides its hostname or uses its own encrypted DNS, routing may fall back to IP, country, or default rules. Diagnostics predict the configured policy and do not verify the actual outbound used.

Handshake status and DNS leak results are shown as unobserved. Traffic statistics count payload routed through the managed engine, excluding protocol overhead and traffic outside the engine; daily history begins when this version starts recording. Applying an active policy change can briefly interrupt connections while the engine restarts.

## Troubleshooting

- **TUN startup fails** — Run the portable application as Administrator, check that `wintun.dll` is present, and disconnect conflicting VPNs.
- **Country data is missing** — Download data for the enabled country rule in **Country Routing** and retry.
- **The connection fails** — Check the WireGuard endpoint, `AllowedIPs`, and DNS settings. An active routing engine alone does not confirm a handshake.
- **The service is unavailable** — Check the Iran Direct Manager service and the Windows account used to install it.

See the [troubleshooting guide](docs/TROUBLESHOOTING.md) for more details.

## Development and builds

Development requires Go 1.27.5 or later, Node.js, pnpm, and NSIS. From the project root, run:

```powershell
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend test
pnpm --dir frontend build
go test -tags 'with_gvisor,with_wireguard,with_quic' ./...
.\scripts\build-windows.ps1
```

See the [development guide](docs/DEVELOPMENT.md) for build and test details.

## Status and documentation

This is an unsigned release candidate. Isolated installation and removal, Windows 10 compatibility, and live routing through a controlled WireGuard peer remain to be verified. Screenshots were captured with an empty profile. The displayed TUN status reflects the environment at the time of capture.

- [Architecture](docs/ARCHITECTURE.md) and [network engine](docs/NETWORK-ENGINE.md)
- [Routing rules](docs/ROUTING-RULES.md), [domain routing](docs/DOMAIN-ROUTING.md), and [country routing](docs/COUNTRY-ROUTING.md)
- [WireGuard](docs/WIREGUARD-INTEGRATION.md), [DNS](docs/DNS.md), and [security](docs/SECURITY.md)
- [Installation](docs/INSTALLATION.md), [API](docs/API.md), and [implementation report](docs/IMPLEMENTATION-REPORT.md)

The project is licensed under [GNU GPL v3](LICENSE). Third-party notices are listed in [NOTICE.md](NOTICE.md).
