# DNS resolver

`core/dns` is the [resolver](glossary.md#resolver): a name in, addresses out. It picks a DNS server by rule, applies `ip_versions`, caches, and hands the addresses back. Every [base transport](glossary.md#base-transport) resolves through it as a `spec.Resolver`, as do the routing `resolve` action and a DNS server's own bootstrap. The resolver owns the DNS message format; server modules only carry messages (see [Sniffers, DNS servers and APIs](sniffers-dns-servers-and-apis.md#dns-server)).

## Two phases

The resolver and the outbounds need each other, so the [builder](builder-and-startup.md#why-dns-has-two-phases) builds it twice. `NewSystemResolver` is what every `Builder` starts with (one `system` server; also what runs with no `dns` section). `AttachServers` then gives it its servers, rules and default once, checks everything and reports all problems together; a second call fails. Before that, a lookup fails clearly. The server set sits behind an `atomic.Pointer`, so choosing a server takes no lock.

## One lookup

1. **Literals.** An IP in text is returned as is. `localhost` and names under it return loopback and never reach a server (RFC 6761).
2. **Name check.** Anything that is not a plain hostname is refused: spaces, control bytes, non-ASCII (an IDN must arrive in ASCII), empty labels, labels over 63 bytes, names over 253. A query never carries bytes a client smuggled into a domain.
3. **Server.** A caller may name one (`ResolveDomainWithServer`). Otherwise the DNS rules are walked in order and the first match wins, else the default. DNS rules read the name only, with routing's grammar (domain fields, `any`, `all`, `not`).
4. **Loop guard.** A lookup already inside this server's query path returns a `LoopError`.
5. **IP versions.** The server's `ip_versions`, else the resolver's: IPv4 only, IPv6 only, prefer IPv4 (default) or prefer IPv6.
6. **Records.** Each type comes from the cache if possible; missing ones (A and AAAA) are asked in parallel. One type failing does not hide the other's addresses.
7. **Failure.** If nothing came back, errors are joined (or `ErrNoAddresses`). All match `ErrLookupFailed`, so the dial classifier can tell DNS from network failures. Names are logged at debug only: a log of what a user reached is evidence on a seized device.

`Query` backs the API's `/dns/query`: one type, one name; only `A` and `AAAA`.

**One query in flight.** `joinFlight` allows one query per cache key (name, type, server); others wait for its result. It runs under a context that keeps the caller's values but not its cancellation; `Close` cancels it. A two-minute safety limit (not a setting) stops a module that never returns from wedging a name.

**Pinned views.** `PinnedTo(serverTag)` returns a resolver that always asks one server. A proxy outbound uses it for its own name (`dns_server`), so it never loops through a DNS server that uses the proxy.

## The loop guard

A DNS server's dialer goes through an outbound, and an outbound resolves its server's name through the resolver, so a config can loop. `check` refuses loops it sees. At run time the lookup path (DNS servers and outbounds) travels in the `context.Context`; reaching a server already on it gives a `LoopError` like `dns server "a" → outbound "p" → dns server "a"`, advising a `dns_server` that avoids the others. The context carries this path only, never anything about a client.

## The cache

A TTL cache in a `shared/lru` bounded by entries (default 4096, PROVISIONAL).

- Shared by default; `per_server` gives each server its own, `disable` turns it off. A lookup naming a server is keyed by it.
- An entry lives for its TTL; TTL zero is not stored. The `system` server has no TTL, so answers are kept 30 seconds.
- Negative answers use the SOA's TTL or minimum, at most 5 minutes (PROVISIONAL), so a forged SOA cannot black-hole a name; without a SOA, 30 seconds.
- `serve_stale` serves an expired entry for `max_stale_age` (default 1 hour, PROVISIONAL) and refreshes in the background through the same flight.
- Hits and stale answers are counted. `FlushCache` empties all caches (the API's flush).

## The messages

`message.go` uses `golang.org/x/net/dns/dnsmessage`. A query has a random ID, `RecursionDesired` and EDNS0 advertising 1232 bytes, padded to a multiple of 128 (RFC 7830, 8467) so an encrypted query hides the name's length. `readAnswer` checks the response answers exactly this query (ID and question), follows CNAMEs up to 16 links and ignores records for any other owner, so injected packets cannot add addresses for a name nobody asked about. An error code is a `ServerFailureError`; a truncated UDP answer is `spec.ErrDNSAnswerTruncated` (no TCP retry yet).

**System server.** `SystemServer` calls `net.DefaultResolver.LookupNetIP` for `ip4` or `ip6`, with a 5 second timeout (PROVISIONAL). Not found is a negative answer.

**Counting.** Each failure gets a fixed reason (timeout, truncated, server failed, no answer, other). Lookups, cache hits and per-server queries (count, duration, failures) are counted.

## Source

- [core/dns](https://github.com/we-apranik/apranik/tree/main/core/dns): `resolver.go`, `server.go`, `rules.go`, `cache.go`, `message.go`, `name.go`, `path.go`, `query.go`
- [core/builder/dns.go](https://github.com/we-apranik/apranik/blob/main/core/builder/dns.go): builds the servers and each one's dialer

## Rules and checklist

- Modules carry messages; core owns the format, server choice and cache.
- Only the base transport resolves. The one exception: a DNS server resolves its own hostname with `dns_server`, else the default, before dialing its outbound.
- Loops are checked at run time as well as at `check`.
- Refuse a hostname the resolver cannot carry, and any response that does not answer the query exactly.
- Names only at debug level. Bound everything: cache entries, CNAME length, flights per key.
- A new DNS rule field is a field in the shared match grammar, with a case in `compileNameMatch` and a clear refusal (`errNonDomainField`) otherwise.
- `intercept_dns`, fake-IP, DoQ/DoH3, an answer filter, `query_type` and TCP retry are open: a design decision.
- Tests cover cache, serve-stale, flights, stats and messages; `resolver_bench_test.go` covers the hot path (see the [performance guide](../contribute/build-with/performance.md)).
