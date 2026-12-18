# Domain routing

The engine sniffs HTTP Host and TLS or QUIC server name when visible. It does not install per-domain Windows routes or treat all traffic to a shared CDN address as one hostname. Host input uses IDNA lookup mapping, lowercasing, and removal of the final DNS root dot. The suffix test uses a label boundary.

When hostname metadata is missing, IP, country, and default policies still apply. Encrypted Client Hello, encrypted DNS, opaque protocols, and applications that use only IP addresses can limit hostname visibility. Policy diagnostics combine the entered hostname and the active resolver results. They cannot prove what hostname the engine observed or which outbound an application used.
