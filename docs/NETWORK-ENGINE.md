# Network engine

The application embeds sing-box with a restricted registry for TUN, direct egress, WireGuard, and DNS transports. The WireGuard endpoint uses userspace IP processing. The sing-box TUN handles IPv4 and IPv6, protocol sniffing, route ordering, and DNS interception. sing-box selects the physical interface through its automatic detection and owns all routes it creates.

Start success means sing-box started and Windows reported the managed adapter up. WireGuard peer handshakes and traffic counters are unobserved by the application. Engine replacement uses a stop and start because this integration has no atomic in-place policy reload. Rollback restores the previous known configuration if possible. Loss of the TUN can permit Windows to resume its existing routing. This deployment provides no persistent kill switch.

Upstream documentation is available for [TUN](https://sing-box.sagernet.org/configuration/inbound/tun/), [protocol sniffing](https://sing-box.sagernet.org/configuration/route/sniff/), and [WireGuard](https://sing-box.sagernet.org/en/docs/configuration/endpoint/wireguard/).
