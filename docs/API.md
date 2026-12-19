# REST API

Routes are scoped to /api/v1 and carried through local IPC. They use JSON request bodies and return JSON except CSV export and the change notification endpoint. Error bodies contain an error string. Responses carry X-Request-ID and are marked no-store. See [OpenAPI](openapi.json) for the route contract.

The desktop asks for a change notification over its native binding and invalidates TanStack Query state after a change or bounded heartbeat. Native IPC clients may subscribe to the server-sent event stream. Diagnostics return a policy prediction with actual route marked unobserved.

`GET /statistics` returns cumulative engine-routed payload bytes (`total`, `vpn`, `direct`), recent download/upload bytes per second, engine state and per-local-day route/direction counters in `history`. History starts when measurement is enabled. Counters exclude protocol overhead, intercepted DNS and traffic outside the managed engine.
