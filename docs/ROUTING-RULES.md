# Routing rules

Rules use first-match precedence. The tiers are exact IP, CIDR, exact domain, suffix, keyword, country, and default route. Within each tier the larger priority wins, with UUID ordering as the final stable tie-break. Disabled entries are skipped. The actions are Direct, VPN, and Block. DNS interception takes precedence over ordinary traffic rules.

An exact domain matches one normalized hostname. A suffix includes the root and its subdomains. A keyword is a case-insensitive ASCII substring of the normalized hostname. Country policies match IP allocations. A lower-ranked rule can still apply outside a higher-ranked rule's matches.

The editor shows known IP and domain overlaps and allows intentional overrides. Country and IP relationships are visible in destination diagnostics. Import validates entries against the current list and prior entries in the same file. Import adds accepted entries without replacing the existing list. Use the export format as the CSV schema. CSV export escapes spreadsheet formula prefixes, and the importer restores the original text.
