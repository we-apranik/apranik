# Sniffers, DNS servers and APIs

The three module kinds that are not transports or [proxy protocols](glossary.md#proxy-protocol).

## Sniffer

`SnifferModule` holds the settings and builds a `Sniffer` with
`NewSniffer()`; the `Sniffer` has `Sniff(payloadPrefix []byte) (SniffResult,
error)`, returning `ErrSniffNeedMoreData` while the bytes so far are only a
prefix.

## DNS server

A DNS server module carries one wire-format DNS message to one upstream and brings the
answer back: `Query(ctx, queryMessage)` returns the response message. `StreamDNSServerModule`
(`tcp`, `dot`, `doh`) and `DatagramDNSServerModule` (`udp`) build it from a dialer that core
creates over the server's `outbound`, with TLS folded on top when the module needs it. Core builds
the queries, reads the answers, picks servers by rule and caches; a module never dials by itself.

## API

`APIModule` holds the settings, which include the address it listens on, and builds an
`APIServer` with `NewAPIServer()`. `Start(ctx, coreProvider)` binds and returns once listening;
`Close()` stops and waits. The server reaches the running core only through one
`APICoreProvider`: small questions about statistics, live conversations, the log, outbounds, a delay
test, a selector, a DNS lookup, the routing rules and reloading the configuration. `core/apicoreprovider` implements it, converting core's types to `spec`'s; the
API imports `spec` and nothing from core.
