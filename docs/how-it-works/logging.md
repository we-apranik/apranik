# Logging

`core/logging` gives every component one leveled logger. Core builds it once and passes it down, so a component logs without choosing the output. [Modules](modules-and-the-registry.md) get no logger (PROVISIONAL): an error carries its reason. `core/logging/sink` holds the outputs and imports `logging`, never the reverse.

## How it works

- **Levels.** Eight RFC 5424 severities over `log/slog`: `DEBUG`, `INFO`, `NOTICE`, `WARNING`, `ERROR`, `CRITICAL`, `ALERT`, `EMERGENCY`. `Logger` adds `Notice`, `Critical`, `Alert`, `Emergency`.
- **Building.** `logging.New(Config{Level, Outputs})` opens each output; if one fails, those already open are closed. No outputs means silent, on purpose: a log of what a user reached is evidence on a seized device.
- **Outputs.** `stderr` and `file` take `format` `logfmt` (stderr default), `json` (file default) or `human`; `color` only with `human`, and `NO_COLOR` wins. `memory` is a ring for APIs; `syslog` takes network, address, tag.
- **Subscriptions.** The chain always ends with a hub, because loggers are derived at build time and a later sink would never be seen. `SubscribeToLog(level, buffered)` gives a channel of records; the [Clash API](apis.md)'s `/logs` uses it. Logging never blocks: a slow client loses records and finds one warning with the count.
- **Sampler.** `Sampler` lets a flood a peer can cause log once per interval with the number suppressed. `core/inbound` and the [NAT](nat.md) use it, 10 seconds (PROVISIONAL).

## Source

| Where | What |
| --- | --- |
| `core/logging` | `New`, `Logger`, levels, hub, `Sampler` |
| `core/logging/sink` | stderr, file, memory, syslog |
| `cmd/apranik/cli` | A bootstrap stderr logger until the configured one exists |

## Rules and checklist

- Never log a credential; use `types.Secret`.
- Anything a peer can trigger at any rate goes through a `Sampler`.
- A log call never blocks.
- A new output is a `sink` type with `Validate` and `Open`; `logging` does not change.
- Messages start with a capital; error strings stay lowercase.
- Test: full subscriber buffer, cancel during logging, no outputs.
