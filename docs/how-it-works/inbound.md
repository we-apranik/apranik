# Inbound

An [inbound](glossary.md#inbound) accepts connections on one listener, runs each one's handshakes in its own goroutine, and hands the payload and its [metadata](glossary.md#metadata) to the [handler](handler.md). `core/inbound` has one implementation, a stream inbound, built by the [builder](builder-and-startup.md#inbounds). It is the only code that sees a connection before the proxy protocol has spoken.

It is made of: the base transport's `StreamListener`; each overlay's server in stack order; a `StreamProxyServer`; optionally the same protocol's datagram-over-stream server, a fallback (a dialer and a destination, always plain TCP) and a UDP associate socket; and the limits `max_tcp_connections` and `max_udp_sessions`.

`Activate(ctx, handler)` grants the associate socket to a proxy server implementing `spec.UDPAssociateHandler`, only when there is one to grant (so a proxy never answers with a general failure instead of "not supported"), then starts the accept loop.

## The accept loop

For each accepted connection:

1. A failed accept is logged and followed by a 10 ms backoff, so an error cannot spin the loop.
2. `max_tcp_connections` is a set of slots. With none free the connection is closed before any handshake, counted as `RefusalMaxTCPConnections` and logged at most once per 10 seconds with the number also refused. Default: no limit.
3. The connection runs in its own goroutine, which holds the slot.

The loop never runs a handshake, so a stalling client holds up only itself.

## One connection

`handleStream`, in order:

1. **Transport metadata.** Records the socket's remote and local ends; the source starts as the remote end.
2. **Overlays.** `wrapServerOverlays` runs each `WrapServerStream` in order under that overlay's `handshake_timeout`. An overlay may replace the source (a CDN's real client); only `SourceEndpoint` and `ProxyProtocol` are copied back. A failure is a counted refusal.
3. **Recording.** With a fallback or a datagram-over-stream server, the stream is wrapped in a recording `peekable.Stream` so the handshake can be replayed. Recording starts above the overlays.
4. **Identify.** With a datagram-over-stream server, `IsDatagramOverStream` peeks, consuming nothing. For a datagram, `AcceptDatagramOverStream` reads the request, recording stops, a `max_udp_sessions` slot is taken (`RefusalMaxUDPSessions` if none) and `HandleDatagram` runs.
5. **Accept.** `AcceptStream` authenticates, reads the destination and returns the payload stream and `Metadata`; recording stops.
6. **Hand off.** The inbound sets `InboundTag` and transport metadata and calls `handler.HandleStream`; its error is logged as a warning.

**SOCKS5 UDP ASSOCIATE** is the exception: `AcceptStream` returns `spec.ErrUDPAssociationRequested`, and `handleUDPAssociate` calls the protocol's `Associate` with the control stream. The returned datagram is the session's client side. When the control stream closes, the session ends; the slot is returned once, when the datagram closes.

## Refusals and the fallback

A refusal is counted once with a fixed reason. For a failed accept:

- An authentication failure (`spec.ErrAuthenticationFailed`) is counted first.
- On `spec.ErrFallbackRequested`, with a fallback and a rewindable recording: recording stops, the fallback is dialed over plain TCP (10 second timeout, PROVISIONAL) and `relay.Stream` replays every byte from the first, bypassing routing and sniffing. If it cannot be dialed: `RefusalFallbackUnreachable`.
- Otherwise the connection is closed as `RefusalProxyHandshakeFailed`, or `RefusalHandshakeTimedOut` for a timeout at any stage.

Closed, reset or silent connections never go to the fallback: only a protocol asking does.

## The `mixed` inbound

`core/inbound/mixed` serves SOCKS5 and HTTP on one port. Core builds it, not a module, because a module may not import `socks5` and `http`.

- `AcceptStream` peeks exactly one byte under `first_byte_timeout` (default 10 seconds, PROVISIONAL): `0x05` goes to SOCKS5, anything else to HTTP.
- It forwards `UDPAssociateHandler` to SOCKS5. `PeekExactly` never reads further, since core hands `Associate` its own carrier and nothing may stay buffered in mixed's wrapper.
- When both halves can change users it is a `UserManager`, pushing each user to both with an undo.

Accepted cost: core knows one byte of two wire formats.

**Users and closing.** `UserManager()` returns the proxy server's `spec.UserManager`, else the datagram-over-stream server's, else nil. `Close` cancels the accept loop, closes the listener, waits for the loop and every live connection, and closes the fallback dialer.

## Source

- [core/inbound](https://github.com/we-apranik/apranik/tree/main/core/inbound): `inbound.go`, `slots.go`, `refusal.go`
- [core/inbound/mixed](https://github.com/we-apranik/apranik/tree/main/core/inbound/mixed)
- [core/net/peekable](https://github.com/we-apranik/apranik/tree/main/core/net/peekable)

## Rules and checklist

- The accept loop never runs a handshake; each runs in the connection's goroutine under its layer's timeout.
- The protocol asks for the fallback, core acts: only `ErrFallbackRequested`, returned before anything was written. A fallback replays from byte one and bypasses routing and sniffing.
- A connection refused by a limit is closed before any handshake and counted. A refusal flood logs once per 10 seconds per kind.
- `Close` returns only after every connection ended.
- A new way to end before the handler is a fixed refusal reason in `core/stats`.
- A new builder input is a `StreamConfig` field, and `CheckInbound` still builds without opening a socket.
- Tests in `core/inbound` cover the accept loop, limits, transport metadata, users and UDP limits.
