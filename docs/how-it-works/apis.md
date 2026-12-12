# APIs and the core provider

An API lets another program read and drive a running Apranik. APIs are [modules](modules-and-the-registry.md) of the `api` kind; the Clash API (`module/api/clash`) is built. An Xray-compatible gRPC API and `/metrics` are open.

Three pieces: `spec.APIModule` (settings; builds an `APIServer` with `Start(ctx, coreProvider)` and `Close()`), `core/apicoreprovider` (the one `spec.APICoreProvider` every API gets) and the module. An API server is the one module kind that opens its own socket, so a taken port fails in `Start` and `run` fails. Core never learns an API's vocabulary, and an API never imports core.

## How it works

**Lifecycle.** The `apis` list is `{type, settings}`. `run` starts APIs last and closes them first, including on [reload](builder-and-startup.md). `check` builds them but never starts them. `Validate` must not listen, dial or read files. `Start` returns once listening; `Close` ends open requests (log streams) and waits.

**The provider.** `apicoreprovider.New(RunningCore{...})` gets the blueprint, built inbounds and outbounds, statistics, log subscription, resolver and reload function, and checks the counts match. `APICoreProvider` is wide and each method does one thing:

| Area | Methods |
| --- | --- |
| Info | `ApranikVersion`, `ConfiguredLogLevel` |
| [Statistics](statistics.md) | `TotalTraffic`, `TotalTCPTraffic`, `TotalUDPTraffic` |
| Conversations | `LiveConversations`, `CloseLiveConversation`, `CloseAllLiveConversations` |
| [Logs](logging.md) | `SubscribeToLog`, `LogFilePath` |
| Outbounds | `OutboundTags`, `OutboundState`, `DefaultOutboundTag`, `MeasureDelay`, `SelectMember` |
| DNS | `QueryDNS`, `FlushDNSCache` |
| Other | `RoutingRules`, `RequestReload`, `ListInboundUsers`, `AddInboundUser`, `RemoveInboundUser` |

Statistics methods return `ErrAPIStatisticsDisabled` when nothing is counted.

**Conversion.** The provider converts core's types to `spec`'s and core's errors to `spec.ErrAPI...` sentinels; a module's own errors (`ErrUserExists`) pass through. Some calls do real work: `MeasureDelay` uses the [delay tester](outbounds.md#the-delay-tester) (the module supplies the defaults); `SelectMember` closes the previous member's conversations; `RemoveInboundUser` closes that user's conversations on that inbound only; `RequestReload` checks the config like `apranik check` and returns when it is accepted, not running; user calls find a `spec.UserManager` by assertion, else `ErrAPINoSuchInbound`.

**Clash API.** One `internal` package per endpoint family (`info`, `traffic`, `connections`, `proxies`, `logs`, `dns`, `rules`, `reload`, `users`, …) on shared `web` and `stream`. Mihomo's shapes where they exist; `/rules`, `/logs/file`, `/reload` and the users routes are Apranik's. `/providers`, `/restart` and `/upgrade` are not built.

## Source

| Where | What |
| --- | --- |
| `spec/api.go` | Contract and `ErrAPI...` |
| `core/apicoreprovider` | The provider, one file per area |
| `module/api/clash` | The Clash module |
| `cmd/apranik/cli/serve.go` | Builds the provider, starts and closes APIs |

## Rules and checklist

- A new `APICoreProvider` method is a `spec` change: ask the owner. One thing, one kind of data.
- An API module imports `spec`, `config/types` and `shared/*` only. Needing more means the provider lacks a method.
- Map core errors to `ErrAPI...` at the provider.
- `Start` binds before returning; `Close` ends requests and waits.
- Audit-log state changes at Info, never a credential.
- Test each error mapping, and `Start` on a taken port.
