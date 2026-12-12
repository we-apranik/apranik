# UDP sessions

`core/net/udp/session` holds one client's [UDP session](glossary.md#udp-session): all its UDP traffic, through whichever outbounds. The [handler](handler.md) makes one per client flow, so two clients never share a [NAT](nat.md). The session only holds sockets; [`relay.Datagrams`](relay.md#datagrams) does the copying.

## How it works

1. **Send.** `Send(payload, to, via)` takes the outbound the handler chose. The first send through an outbound checks it lists UDP, calls `via.CreateDatagram` (outside the lock) and stores the result by tag. Later sends reuse it. If two sends race, the loser closes its datagram.
2. **Receive.** Each outbound datagram has a goroutine that reads replies into a pooled buffer and sends them on one channel, `Replies()`. A `Reply` has the payload, its source and the outbound's tag. The receiver must call `Reply.Release`.
3. **Backpressure.** The channel is unbuffered: a slow client blocks the reply goroutine and the kernel buffer is the queue. A blocked reply is dropped when its datagram closes or the session ends.
4. **Ending.** `Close()` (`ErrClosed`) or the idle timer (`ErrIdle`) closes `Done()`, closes every outbound datagram and flushes counts.

**Idle timeout.** 5 minutes by default (PROVISIONAL), the inbound's `udp_session_idle_timeout`. Traffic only stores a timestamp; a timer reads it and either ends the session or resets for the time left. UDP has no close, so silence is the only end signal.

**Counting.** The session keeps pending counts for the client and per outbound datagram, and adds them to [statistics](statistics.md) every 64 datagrams, when it ends and on `FlushCounts`. Readers lag by that much. Failures count as dial failures or drops (`OutboundDropOpenFailed`, `SendFailed`, `TooLargeFromOutbound`). For a [group](outbound-groups.md), `CarryingOutboundTags` names the group and its member.

## Source

| Where | What |
| --- | --- |
| `core/net/udp/session/session.go` | `Session`, `Send`, reply loops, idle timer |
| `core/net/udp/session/pending.go` | Pending counts, flush every 64 |
| `core/net/udp/udp.go` | `BufferPool` |
| `core/route/handler` | Creates sessions, runs the flush sweeper |

## Rules and checklist

- A session holds sockets only. Routing stays in the handler, copying in the relay.
- One datagram per outbound. An outbound that needs one stream per destination does it inside its own `CreateDatagram`.
- Never block under the mutex. Whoever removes an outbound datagram from the map closes it.
- An undelivered reply is released and counted.
- Test under `-race`: end while a reply loop is blocked; send while ending.
