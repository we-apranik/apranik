# Handler

The [handler](glossary.md#handler) is the one `component.TrafficHandler` every inbound calls. It asks the router where a request goes, dials the outbound, runs the relay, and owns each [UDP session](glossary.md#udp-session) and its routing cache. `cmd/apranik/cli` makes one per inbound, so that inbound's timeouts, limits and resume settings apply; they share the router, resolver and statistics.

## One TCP connection

`HandleStream(ctx, clientStream, metadata)`, in the connection's goroutine:

1. **Route.** `informant.NewStream` wraps the stream and metadata; `Router.Route` returns a `Decision`. If a rule sniffed, the handler takes `StreamToRelay()` (peeked bytes replayed) and the updated metadata, with `Sniffed`.
2. **Failure or block.** A routing failure closes the stream and returns the error. A rule hit is counted; a block closes the stream, counts `RefusalBlockedByRule` and returns nil, since a block is not a failure.
3. **Dial.** `decision.Outbound.DialStream`. With `stats.dial_health` the time is counted. A failure closes the client, counts a dial failure with a fixed reason and returns the error.
4. **Count and track.** The counters the relay feeds are worked out once (inbound, user, the outbound and every outbound beneath a group). With `stats.tracking` the relay runs under a cancellable context and is registered so the API can close it.
5. **Relay.** `relay.Stream` with the inbound's `tcp_idle_timeout`. An idle timeout or an API-requested cancel returns nil; anything else is returned.

`classifyDialError` reads only what the standard library and resolver say, never error text: cancelled, DNS failed, timeout, refused, reset, unreachable, TLS handshake failed, or other. A proxy refusing in its own protocol counts as other.

## One UDP session

`HandleDatagram(ctx, clientDatagram, metadata)` serves one client's whole flow:

1. **Resume.** With XUDP Global ID resuming on and an ID in the metadata, [`resumable.Registry.Connect`](resumable-udp-sessions.md) runs. A returning client gets its held session and this call waits until its stream ends; a new one gets a stand-in as client side.
2. **Session.** `session.New` makes the [session](udp-sessions.md), with one `udpSessionRoutingCache` and, with tracking on, bounded live entries per (session, destination).
3. **Relay.** `relay.Datagrams` moves datagrams, asking the routing cache for each destination's outbound. A cached block ends that datagram only (`relay.ErrDestinationBlocked`).
4. **End.** Idle or closed returns nil, as does an API cancel.

**Routing cache.** Everything in a session's metadata but the destination is fixed, so the destination is a correct key. It is an LRU of `udp_routing_cache_max_entries_per_session` (default 1024, PROVISIONAL), and entries expire after `udp_routing_cache_entry_idle_timeout` (default 1 minute, PROVISIONAL), even before a sweep.

- A block is cached; a failure is not.
- When full, the least recently used destination is forgotten and routed again if it returns. Nothing is allowed because of the limit.
- Two goroutines asking for the same new destination share one routing call.

`routeUDPDestination` copies the metadata, sets UDP and the destination, and routes through `informant.NewUDPSession`, which never sniffs.

**Sweeping.** One `periodicSweeper` goroutine serves all a handler's sessions. It starts with the first session, stops with the last, and calls `sweep()` on each routing cache, live-entry set and count flusher. The interval is a quarter of the smaller idle time, at most 1 second. The cache is ordered by last use, so a sweep stops at the first live entry and costs what it removes.

**Informants.** `informant.Stream` sniffs only when a rule asks, wrapping the stream for peeking only then; an unsniffed connection is relayed untouched. `informant.UDPSession` never sniffs. Both resolve the destination's domain once through the resolver; an IP, a failed lookup or no resolver gives nothing. The destination is never rewritten.

## Source

- [core/route/handler](https://github.com/we-apranik/apranik/tree/main/core/route/handler): `handler.go`, `udp_session_routing_cache.go`, `udp_periodic_sweeper.go`, `udp_session_live_entries.go`, `dial_failure.go`
- [core/route/informant](https://github.com/we-apranik/apranik/tree/main/core/route/informant)

## Rules and checklist

- A block is a counted refusal, not an error.
- UDP routes per destination, never per datagram; a failure is never cached.
- Never rewrite `Metadata.Destination`.
- Counters are worked out once per connection, not per read.
- A UDP session holds no timer: the shared sweeper owns the clocks.
- Anything new a UDP session keeps in memory is bounded and swept.
- A new `HandleStream` outcome is counted with a fixed reason.
- Cover it in `core/route/handler` tests, including real-socket UDP, goroutine and memory tests.
