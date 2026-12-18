# IP routing

Exact addresses and CIDRs accept IPv4 and IPv6. Input is normalized with Go net/netip. Rules mask network prefixes, remove IPv4-mapped notation on exact addresses, and reject scoped addresses and mapped CIDR prefixes. Explicit exact addresses outrank CIDR rules. A WireGuard profile must cover a destination in its AllowedIPs to carry it. VPN routes have no configured fallback to Direct.
