# Relay

`core/relay` is the copy loop. A [proxy protocol](glossary.md#proxy-protocol) returns a carrier and moves no bytes, so this is the only place payload is copied between a client and its outbound. `relay.Stream` serves TCP and `relay.Datagrams` a [UDP session](glossary.md#udp-session); the [handler](handler.md) calls both. It knows nothing of routing or sockets.

## Streams

`relay.Stream(ctx, clientSide, remoteSide, idleTimeout, counters, connectionBytes)` copies both ways until both directions end, then closes both sides.

1. **Two loops.** One goroutine copies uplink, the caller's copies downlink, each with `io.CopyBuffer` and a 32 KiB pooled buffer, so short connections stay off the heap.
2. **Half-close.** When one direction ends, `CloseWrite` on the other side lets the far end see end-of-input while its reply still flows. A carrier that cannot (`spec.ErrNoHalfClose`, such as WebSocket) is closed at once, which ends the other direction too; what the other side was still sending is cut. No half-close failure ever fails the relay.
3. **Cancellation.** `context.AfterFunc` closes both sides when the context ends.
4. **Idle timeout.** With `idleTimeout` above zero, a timer checks the last read that returned bytes in either direction. After a full silent timeout both sides close and `ErrStreamIdle` returns; otherwise the timer resets for the time left. The handler passes `tcp_idle_timeout` (default 5 minutes, PROVISIONAL); negative disables it.
5. **Counting.** When there is anything to watch, `observedReader` marks activity and adds to the handler's counters and the connection's byte counter. Otherwise the source is read directly. Uplink is what the client sent, downlink what the outbound returned, above the proxy layer: payload, not wire bytes.
6. **Result.** `ErrStreamIdle`, else the context's error if it ended during a failed copy, else the first direction error, or nil.

## Datagrams

`relay.Datagrams(ctx, config)` joins a client's datagram and the UDP session, in two directions; the first to end ends both, and the relay waits for the other before returning.

- **Client to session.** Reads a datagram and destination, asks `OutboundForDestination` (the handler's routing cache) for the outbound, sends through the session. One that fails to route or send is dropped and counted; one bad destination never ends the session. Only a read error other than `spec.ErrMessageTooLong` ends this direction.
- **Session to client.** Writes each merged reply under its source destination. A reply that cannot be written is counted `OutboundDropReplyNotDelivered`; its buffer is released either way.

**Drops** are counted once, where lost, by a fixed reason:

| Where | Reason |
| --- | --- |
| Client read too large | `InboundDropTooLargeFromClient` |
| Blocked by a rule | `InboundDropBlockedByRule` |
| Routing failed | `InboundDropRoutingFailed` |
| Outbound cannot carry UDP | `InboundDropOutboundCannotCarryUDP` |
| Session ended | `InboundDropSessionEnded` |
| Other, inbound side | `InboundDropOther` |
| Reply not written to the client | `OutboundDropReplyNotDelivered` |

Failing to open or send on the outbound is the outbound's loss, counted there (`inboundDropReasonOfSendFailure` says "not lost on the inbound side" for `session.ErrOpeningOutbound` and `ErrSendingToOutbound`).

## Source

- [core/relay](https://github.com/we-apranik/apranik/tree/main/core/relay): `stream.go`, `datagram.go`

## Rules and checklist

- Copy payload only; never parse or route it.
- A half-close failure never fails a relay; both sides are always closed on return.
- A datagram that cannot be routed or sent is dropped alone.
- Every drop is counted once with a fixed reason, never per user.
- No allocation per read or datagram: pool buffers.
- Read the [performance guide](../contribute/build-with/performance.md) and quote benchmarks before and after.
- A new way to lose a datagram is a new reason in `core/stats` and a row above.
- Keep the half-close and cancellation tests in `stream_test.go` passing; `datagram_test.go` and `datagram_stats_test.go` cover datagrams.
