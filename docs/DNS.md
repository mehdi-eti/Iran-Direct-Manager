# DNS

The default resolver is the first DNS IP in the imported WireGuard profile, reached over the VPN. Profiles without DNS need an explicit selection. System mode uses sing-box's local Windows DNS transport. Custom mode sends DNS through VPN. Direct mode uses the supplied resolver on the detected physical interface. When configured, the direct-domain resolver is selected by the first matching domain rule with Direct action. The bootstrapping transport is Windows local DNS for resolver and endpoint hostnames.

Custom resolver syntax accepts an IP literal, HTTPS URL with optional path, or TLS URL. Ordinary DNS is intercepted by sing-box while its TUN is active. The app does not set system-wide DNS manually. Application-managed DoH and DoT may bypass that DNS policy. The cache flush clears the active sing-box DNS cache. Diagnostics use sing-box while the engine is active and the Windows resolver otherwise. Resolver leak verification requires observing queries in a controlled network.
