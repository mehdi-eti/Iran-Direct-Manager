# Architecture

The Wails v2 desktop process embeds React/Vite assets. React calls one native request binding. The installed binding uses HTTP over a local Windows named pipe and verifies the server PID against Windows SCM before sending requests. Echo runs inside the service. In portable mode Echo dispatches in the desktop process. There is no HTTP listener on TCP.

The service owns the sing-box engine, SQLite database, scheduler, and DPAPI key protection. The control layer serializes mutations. A live network mutation constructs and validates the candidate before replacing the TUN. It persists only after Windows reports the adapter up. If activation or persistence fails, the previous configuration is restarted. The restart window can briefly interrupt routing.

Schema version 1 uses a singleton SQLite configuration document plus a migration version. It contains rules, DNS mode, settings, profile metadata, country prefixes, activity, and a distinct protected-key field keyed by profile UUID. API snapshots omit protected keys and country prefix bodies. Closing the service cancels scheduled work and closes the engine before the database.
