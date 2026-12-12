# Builder and startup

The [builder](glossary.md#builder) turns a [blueprint](glossary.md#blueprint) into running inbounds, outbounds and a router. `apranik run` and `apranik check` share the build, so a config that checks clean builds the same way when it runs.

## Startup order

`cmd/apranik/cli` loads the config and reports diagnostics; with an error nothing starts. Then `startCore`:

1. `builder.New` opens the log outputs and starts a system resolver. It is registered to close first, so it closes last.
2. `BuildRouting` builds what inbounds route through: `BuildStats` (a counter slot per tag), `LoadDatasets` (each file once), `UseDNS` (replaces the system resolver with the `dns` section's), `BuildOutbounds`, `BuildDNS` (builds each DNS server and attaches servers and rules) and `BuildRouter` (without `routing`, the first outbound is the default).
3. `StartProbing` starts the groups' background tests. Only `run` does this.
4. Per inbound, in config order: `BuildInbound`, `handler.New` with its timeouts and limits, then `Activate`, which starts the accept loop.
5. With `apis`, `apicoreprovider.New` builds the one provider and each API module starts, last.

Closing runs it backwards: APIs, inbounds, probes, outbounds, builder.

## Why DNS has two phases

Every base transport resolves through the resolver, so `UseDNS` must run before the first outbound exists (it refuses afterwards). But a DNS server dials through an outbound, so `BuildDNS` can only run after them. A DNS server with no `outbound` gets an internal freedom tagged `dns-default-freedom`, which the builder closes.

## Outbounds

`BuildOutbounds` builds freedom and proxy outbounds in config order, then each group once its members exist; missing or mutually waiting members are an error. On failure, built ones are closed.

A proxy outbound:

1. Its server's name resolves through the resolver, or the DNS server named by its `dns_server`, so a DNS server using this proxy cannot loop back into it.
2. `buildStreamDialer` folds the base transport's dialer and each overlay's client into one dialer: dial, then `WrapClientStream` in stack order.
3. `ConfigureMuxCool` and `ConfigureProxyRequestTiming` run on modules that have them, before any client exists.
4. `NewStreamClient`, plus `NewDatagramOverStreamClient` when the protocol carries UDP in a stream.
5. With Mux.Cool support and the Global ID enabled, the outbound gets the builder's one deriver.

## Inbounds

`prepareInbound` builds everything but the socket and refuses a `network` of `udp` (no datagram proxy module exists) and a stack with no base transport. It builds each overlay's server, the proxy server (for `mixed`, both halves joined by `core/inbound/mixed`) and the datagram-over-stream server when the protocol has one. A `fallback` gets its own plain-TCP dialer, never the inbound's stack. `BuildInbound` then opens the listener and calls `inbound.NewStream`.

## Check and run

`Verify`, what `apranik check` calls, runs `BuildRouting` and `CheckInbound` per inbound (`prepareInbound`, result discarded), so an unloadable certificate or unreadable dataset is found. It opens no listener unless `VerifyOptions.CheckPorts` is set, never dials, never probes, opens no log output, and reports every inbound's refusal together.

**Reload.** `SIGHUP` or an API's `RequestReload` reloads the source and runs `Verify`. A failing config changes nothing. Otherwise everything closes and `startCore` runs again; if that fails, the previous config starts again. Statistics restart from zero.

## Source

- [core/builder](https://github.com/we-apranik/apranik/tree/main/core/builder): `builder.go`, `dns.go`, `verify.go`
- [cmd/apranik/cli/serve.go](https://github.com/we-apranik/apranik/blob/main/cmd/apranik/cli/serve.go): `startCore`, `startComponents`, reload loop
- [core/blueprint](https://github.com/we-apranik/apranik/tree/main/core/blueprint)

## Rules and checklist

- Whatever a step opens is closed when a later step fails.
- `run` and `check` share `BuildRouting`; a new build step goes in it or in `prepareInbound` so `Verify` runs it.
- The builder names only `tcp` and `udp`, for the fallback, the SOCKS5 associate socket and the default DNS outbound. Everything else comes from the blueprint.
- A new setting the builder reads is also a blueprint field, and `config.Check` refuses bad values first.
- Tests build from a blueprint without the parser; each feature has an `*_end_to_end_test.go`.
