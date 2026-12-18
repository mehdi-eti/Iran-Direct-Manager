# Country routing

IPdeny provides family-specific aggregated country prefixes, corroborated against RIPEstat country resource data. The downloader validates prefix syntax, scope, family, and agreement before modeling the intersection of both datasets. A failed update preserves the previous data. Allocation country is an approximation of destination location.

The scheduler refreshes one enabled country per tick and targets 24-hour intervals with exponential failure backoff. Manual refresh and scheduled updates share a nonoverlapping update lock. Each installed record exposes family counts, the last successful refresh, and its normal next refresh time.
