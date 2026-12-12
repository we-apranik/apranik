# Statistics

`core/stats` counts what passes through core, for the operator and for [APIs](apis.md). Core does all counting; a module gets no counter, so a new protocol is counted for free.

One `stats.Registry` is built per run (`BuildStats`, see [builder](builder-and-startup.md)). Each component gets its own nil-safe object from it:

- **Inbounds:** bytes, connections, refusals by reason, authentication failures, fallbacks, datagram drops.
- **Outbounds:** the same base, dial failures by reason, optional dial times, drops. Groups are marked.
- **Users:** `Counters` by name, merged across inbounds.
- **Rules:** hits per location (`routing.rules[3]`, `default`).
- **DNS:** lookups, cache hits, stale answers, failures, per-server queries.

Counters are atomic, never reset and never persisted; a restart starts from zero and `StartedAt` shows it. A nil registry or counter accepts every call and does nothing.

## How it works

- **What a byte is.** Payload above the [proxy layer](proxy-kinds.md), TCP and UDP apart plus their sum. Uplink is what the outbound accepted. No cross product: per inbound, per outbound, per user.
- **Who writes.** The [relay](relay.md) adds stream bytes as it reads. A [UDP session](udp-sessions.md) batches: every 64 datagrams, every second, on end. `core/inbound` counts refusals and authentication failures with fixed reasons. Dial errors are classified (`DialTimeout`, `DialRefused`, `DialUnreachable`, …). Datagram drops are counted once where lost, never per user.
- **Users.** A user's counters are created when core first asks for them, after authentication, so an unauthenticated peer creates nothing. A removed user's counters stay.
- **Reads.** One method per kind of data (`TotalTraffic`, `InboundTraffic`, `OutboundTraffic`, `UserTraffic`, `RuleHits`, `DNS`, `LiveConnections`, `OnlineUsers`); there is no consistent snapshot, because that would need a lock on the hot path. Sum outbounds only where `IsGroup` is false, or bytes count twice.
- **Live conversations.** With `stats.tracking.enabled` (on by default when an `apis` entry exists), each dialed connection registers a `Conversation` (about 350 bytes) in one of 16 locked shards. A UDP entry is per (session, destination) and ends after `udp_entry_idle_timeout` (1 minute), with its session, or as least recently used past `udp_max_entries_per_session` (1024).
- **Closing.** A conversation holds the cancel function of its relay's context; `CloseLiveConversation` calls it. Closing a UDP entry ends its session. Removing a user and switching a selector use this.
- **Online users** are a read over the live list; no address history is kept.

Not built, on purpose: last-active times, quotas, expiry, IP limits, wire bytes, per-IP counters. Panels do those.

## Source

| Where | What |
| --- | --- |
| `core/stats/registry.go`, `counters.go` | `Registry`, counters |
| `core/stats/reasons.go`, `dns.go` | Fixed reasons, DNS counters |
| `core/stats/conversations.go`, `snapshot.go` | Live conversations, read types |

## Rules and checklist

- Modules get no counters; core counts around them.
- Counter methods tolerate a nil receiver.
- Reasons are fixed enums, so labels never grow from peer input.
- No new lock on a path a byte or datagram crosses; batch instead.
- A new read gets its own method, not a combined snapshot.
- Test under `-race` with concurrent writers and a reader.
