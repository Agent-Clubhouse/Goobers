# cmd/goobers growth: lightweight JSON daemon inspection

The `status --daemon --json` mode adds a small JSON adapter around the existing
native root-identity, daemon-lock and heartbeat inspection. It deliberately
returns before workflow compilation, run-history enumeration, reporting metrics,
provider queries and human advisory diagnostics. This makes the command suitable
for maintenance callers without changing the existing human-readable mode.

The command package grows by the flag/help wiring and one small adapter file;
ownership and liveness rules are reused rather than copied. The separate
first-PR fallback bound remains in `internal/readservice`. The shared command
snapshot is not re-pinned, so this declaration applies only to this change.
