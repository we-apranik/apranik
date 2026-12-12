# NAT

`core/net/udp/nat` is [freedom's](outbounds.md) UDP. Freedom sends straight to each destination, so the datagram it gives a [UDP session](udp-sessions.md) is a set of sockets behaving like a router, in RFC 4787's terms: **mapping** decides which destinations share a local port, **filtering** decides which replies get in. The outbound's `settings.nat` sets the `Policy`.

## How it works

| Setting | Values | Default |
| --- | --- | --- |
| `mapping` | `endpoint-independent`, `address-dependent`, `address-and-port-dependent` | `endpoint-independent` |
| `filtering` | same three | `address-and-port-dependent` |
| `idle_timeout` | above zero | 5 minutes (PROVISIONAL) |

`NewPolicy` validates; `New` refuses the zero `Policy`.

1. **Mapping.** `WriteTo` computes a key from the destination: one shared key, the host, or host and port. The first write for a key calls the `CreateDatagramFunc` (outside the lock; a racing loser closes its socket) and starts a read loop. A domain stays a domain in the key.
2. **Filtering.** The read loop asks the mapping whether to accept each reply: anything, any host it sent to, or only a host and port it sent to. A rejected reply is dropped and counted through `WithReplyRejected` (`rejected_by_nat`); the log gets one notice per 10 seconds.
3. **Domains.** A reply comes from an IP, but the client sent to a name. When the socket reports where a name went (`spec.ResolvedWriter`, implemented by the base `udp` transport), the mapping records it, accepts replies from that address and reports them under the name, only if exactly one name claims the address. A literally contacted peer is never translated; an exact IP and port match wins next.
4. **Replies and idle.** `ReadFrom` reads an unbuffered channel, so a slow client blocks the loop. An oversized reply is dropped and counted; the socket stays. A mapping ends after the idle timeout; only a successful send or accepted reply counts as activity.

## Source

| Where | What |
| --- | --- |
| `core/net/udp/nat/nat.go` | `Policy`, `Datagram`, mappings, filtering |
| `core/outbound` | Freedom builds one per UDP session |
| `module/transport/base/udp` | The sockets, and `ResolvedWriter` |

## Rules and checklist

- RFC 4787 vocabulary and `spec.Datagram` only; no routing, no sessions.
- A new behaviour is a constant plus its `Valid` case.
- `onReplyTooLarge` and `onReplyRejected` run on the read loop and must not block.
- Create sockets outside the lock, insert under it.
- Keep the domain translation order; each rung has a test.
- Test under `-race`: racing creates, close during a blocked read loop, each filtering kind.
