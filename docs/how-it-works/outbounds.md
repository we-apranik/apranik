# Outbounds

An [outbound](glossary.md#outbound) is where traffic leaves. `core/outbound` builds the **proxy outbound** and **freedom**, plus the `DelayTester` that groups and the API share. [Groups](outbound-groups.md) are separate; blocking is a routing action, not an outbound. Nothing here bounds a dial or handshake: each transport and protocol bounds its own.

Every outbound is a `component.Outbound` ([Component roles](component-roles.md#outbound)): a tag, its networks (stated in advance, so a UDP session can refuse one that cannot serve it), `DialStream`, `CreateDatagram` and `Close`.

## Proxy outbound

`outbound.NewStream` gets, from the [builder](builder-and-startup.md#outbounds): the server's address, a dialer (base transport with overlays folded in), a proxy client, an optional datagram-over-stream client and the XUDP Global ID deriver.

**TCP.** `DialStream` refuses UDP with `spec.ErrUnsupportedNetwork`, dials the server, and calls `RequestStream` on the connected stream. Here an address changes meaning: below it is the proxy server's, above it the real destination. The client sends its request lazily, with the first payload or after `proxy_request_timing.max_delay`. A failed handshake closes the stream.

**UDP.** `Networks` includes UDP only with a datagram-over-stream client or a UDP ASSOCIATE client (SOCKS5). `CreateDatagram` asks where the client writes a destination (`DatagramDestinationIsWritten`):

| Placement | Protocols | What the outbound does |
| --- | --- | --- |
| In every datagram | Trojan, XUDP | One stream for the session, `RequestDatagramOverStream`. With the Global ID on, it first sets `Metadata.XUDPGlobalID` from the session's source |
| In the stream request | Plain VLESS | Returns a `datagramOverStreamPerDestination` |
| Own socket | SOCKS5 | `RequestAssociation` on a control stream; datagrams use a bound local socket core grants |

**One stream per destination.** A protocol that names the destination once cannot share a stream, so `datagramOverStreamPerDestination` keeps a datagram per destination:

- The first write to a destination dials synchronously, outside the lock (a slow server must not stall `Close` or reply loops), and calls `RequestDatagramOverStream`. A failure wraps `component.ErrOpeningDatagramForDestination`, so the session counts the outbound as failing to open.
- One goroutine per destination feeds replies into one channel; `ReadFrom` merges them, and an oversized reply is `spec.ErrMessageTooLong`.
- A failed write drops that destination only; the next write dials again.
- No cap and no idle close per destination (decided; the risk is file descriptors). The session's idle timeout ends them all.

**XUDP Global ID.** `XUDPGlobalIDDeriver` is HMAC-SHA256 over the session's source under a random key made at builder start, cut to eight bytes. The same source gives the same ID while the core runs, so a reconnecting client names its session, and nobody can derive an ID from an address. One deriver serves all outbounds.

## Freedom

`outbound.NewFreedom` sends straight to each destination. Core builds it; it takes no server.

- **TCP.** `DialStream` uses its stream dialer: `tcp` plus only overlays needing no server side. Without one: `ErrUnsupportedNetwork`.
- **UDP.** `CreateDatagram` builds a [`nat.Datagram`](nat.md) from the datagram dialer and the policy (default if none), with counters for rejected and oversized replies, reading into pooled buffers.

`Networks` lists TCP with a stream dialer and UDP with a datagram dialer.

## The delay tester

`DelayTester` is the one HTTP request through an outbound that a [group's probe](outbound-groups.md#probing) and the API's delay test share. It has no defaults: the caller gives the URL, passing statuses (`100-599` passes any) and timeout. `MeasureDelay` dials the target through the outbound, adds TLS for `https`, writes a `GET` with no `User-Agent` and `Connection: close`, and returns the time to the status line. A status outside the set is an error. The stream closes when the context ends. It is never routed.

## Source

- [core/outbound](https://github.com/we-apranik/apranik/tree/main/core/outbound): `outbound.go`, `freedom.go`, `datagram_over_stream_per_destination.go`, `xudp_global_id.go`, `delay_tester.go`

## Rules and checklist

- State networks in advance; refuse others with `spec.ErrUnsupportedNetwork`.
- A proxy outbound never builds a transport; it is handed a dialer.
- Where a destination is written decides the datagram's shape, not the outbound.
- Core derives the Global ID; the module only carries it.
- A delay test is never routed.
- A new datagram placement is a spec decision, a new `CreateDatagram` case, and the default branch keeps refusing unknown ones.
- Close everything on every failure path.
- Counting belongs to the handler and session; freedom's NAT is the exception, since only it sees the replies it drops.
- Tests cover the per-destination datagram, freedom's NAT construction, the delay tester and the deriver.
