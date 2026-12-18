# WireGuard integration

Export or save a client configuration from the official WireGuard Windows client and import the .conf file under WireGuard. The importer supports one Interface and one Peer, client addresses, peer endpoint, AllowedIPs, DNS IPs, MTU, optional preshared key, and keepalive. It rejects hooks, unknown settings, and multi-peer profiles.

Imports are independent of official WireGuard configuration and service state. Imported profiles appear in the app's selection list. Windows DPAPI encrypts keys under the serving Windows identity. Plaintext is processed in memory for import and engine configuration. Configure suitable peer AllowedIPs and address families for the expected traffic.
