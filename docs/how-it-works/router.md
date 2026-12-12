# Router and matching

The [router](glossary.md#router) decides where a request goes. It holds the routing rules compiled once, evaluates them in order and returns a `component.Decision`: an outbound, or a block. One router is shared by every inbound and holds no per-request state. `core/route/router/match` holds the lookup structures rules compile into.

## Compiling

`router.New` runs once, from the [builder](builder-and-startup.md)'s `BuildRouter`. Each rule's `match` becomes a `condition` and its `action` a `compiledAction`. Every problem is collected with its location (`routing.rules[3]`) and the build fails with all of them.

An **action** is one of `route` (an outbound that must exist), `block`, `sniff` (sniffers and a timeout, built once with `NewSniffer()`) or `resolve` (an optional DNS server tag). `default_action` must route or block. Without `routing`, `NewWithDefaultOutbound` uses the first outbound, location `default`.

**Conditions.** A `match` compiles to an `allOf`: **fields AND, values inside a field OR**. `any` is an `anyOf` of nested matches, `all` adds each, `not` wraps one; they nest. A rule with no fields matches everything.

| Reads | Conditions |
| --- | --- |
| The request | `inbound`, `network`, `user` |
| The destination | `domain`, `domain_suffix`, `domain_keyword`, `domain_regex`, `ip`, `ip_is_private`, `ip_version`, `port`, `port_range` |
| The source | `source_ip`, `source_ip_is_private`, `source_port`, `source_port_range` |
| The accepted socket | `inbound_local_ip`, `inbound_local_port`, `inbound_local_port_range` |
| A sniffer's result | `sniffed_protocol`, `sniffed_request_header`, `sniffed_browser_family` |
| A [dataset](glossary.md#dataset) | `domain_in_dataset`, `ip_in_dataset`, `source_ip_in_dataset` (compile fails for a missing tag or the wrong kind) |

## Routing

`Route(ctx, informant)` builds a `routedRequest` and walks the rules in order, skipping non-matches:

| Action | Effect |
| --- | --- |
| `route` | Return the outbound and the rule's location |
| `block` | Return a decision with no outbound |
| `sniff` | The informant sniffs, the result is stored, go on |
| `resolve` | The informant resolves the domain, addresses stored, go on |

The first `route` or `block` wins; otherwise the default, location `default`. The informant does each of `sniff` and `resolve` once, so repeating one costs nothing. The router never touches the stream and never resolves on its own.

**What a condition reads.**

- **Domain fields:** the sniffed name if any, else the destination's domain, lower-cased without a trailing dot, once per request (again when a sniff arrives). An IP destination with nothing sniffed has no name.
- **IP fields:** only an IP destination, or the addresses a `resolve` stored (any matches, IPv4-mapped unmapped).
- **Source fields:** `Transport.SourceEndpoint`, possibly replaced by an overlay with the real client.
- **Sniffed fields:** `Metadata.Sniffed`, filled only after a `sniff`. `sniffed_request_header` needs every named header present and matching its regex.
- **`user`:** never matches a request with no user.

## Matching structures

| Matcher | Lookup |
| --- | --- |
| `DomainMatcher` | Exact and suffix in maps, keywords by substring, regex by `MatchString`. Suffixes go label by label from the whole name down: `google.com` matches `mail.google.com`, never `notgoogle.com` |
| `PrefixMatcher` | IPv4 and IPv6 ranges merged and sorted at build; one binary search per lookup |
| `PortMatcher` | Port ranges |
| `IsPrivateAddress` | `ip_is_private`: private, loopback, link-local, multicast, unspecified, plus Xray's `geoip:private` reserved ranges (e.g. `100.64.0.0/10`, `198.18.0.0/15`) |

`198.18.0.0/15` is also sing-box's and Clash's fake-IP range. Apranik has no fake-IP, so one would have to be mapped back to its name before rules run.

The `Decision` carries the rule's location; the handler counts it with `stats.RuleHit`, one counter per location plus `default`.

## Source

- [core/route/router](https://github.com/we-apranik/apranik/tree/main/core/route/router): `router.go`, `compile.go`, `condition.go`, `request.go`
- [core/route/router/match](https://github.com/we-apranik/apranik/tree/main/core/route/router/match): `domain.go`, `prefix.go`, `port.go`, `private.go`
- [core/blueprint/routing.go](https://github.com/we-apranik/apranik/blob/main/core/blueprint/routing.go)

## Rules and checklist

- Stateless and shared: per-request state lives in the `routedRequest` made in `Route`.
- First `route` or `block` wins; `sniff` and `resolve` never decide.
- Never resolve a domain or rewrite the destination.
- Do anything expensive at compile time: sort ranges, build maps, compile regexes, build sniffers.
- A compile error names the rule's location; all are reported together.
- A new match field is a blueprint field, a `condition` and a case in `compileMatch`; `config` parses it and `config.Check` refuses bad values; document it under Configuration.
- A new action needs cases in `Route` and `compileAction`, and a decision on whether it may be `default_action`.
- Matchers are tested in `match`; decision order in `router_test.go`.
