# Core packages

| Package | Responsibility |
| --- | --- |
| `core/component` | the roles core's own parts play for each other: `Inbound`, `Outbound`, `Router` (with its `RouterTrafficInformant` and `Decision`), `TrafficHandler`; modules never use them |
| `core/registry` | name → module constructor, per kind (a proxy protocol is one entry under all the kinds it fills), with clear errors for a name used in the wrong position |
| `core/blueprint` | a validated description of every inbound, outbound and routing rule; nothing is opened |
| `core/builder` | blueprint → `component.Inbound` / `component.Outbound` / `component.Router`; builds each module's components, joins an outbound's dialer and overlay clients; grants the UDP associate socket; loads datasets for the router |
| `core/inbound` | accept loop, per-connection overlay handshakes, handshake timeout, identifying which payload a request asks for, fallback, handing a UDP association to the handler |
| `core/inbound/mixed` | the special inbound protocol `mixed`: a `spec.StreamProxyServer` that picks the SOCKS5 or HTTP server from the first byte |
| `core/apicoreprovider` | the one `spec.APICoreProvider` every API module gets: statistics, live conversations and closing them, a log subscription, outbound state, a delay test, choosing a selector's member, a DNS lookup and flushing its cache, the routing rules as text, asking for a reload |
| `core/sniff` | peeks the start of a stream through `core/net/peekable`, runs sniffers; called by the handler when a rule's `sniff` action asks |
| `core/net/peekable` | `spec.PeekableStream`; a recording mode that replays a refused handshake to the fallback |
| `core/route/router` | `component.Router`: rules compiled once, evaluated in order, first decision wins; shared by every inbound |
| `core/route/router/match` | the lookup structures rules compile into: domains (exact, suffix by label, keyword, regex), IP ranges (sorted, merged, binary search), ports; `ip_is_private` |
| `core/route/dataset` | loads datasets, reading each file once; `dataset/geodata` decodes V2Ray's `geosite.dat` and `geoip.dat` with the standard library |
| `core/route/handler` | `component.TrafficHandler`: dials, relays; owns each UDP session and its routing cache |
| `core/route/informant` | the handler's `component.RouterTrafficInformant`s: `Stream` (sniffs when a rule asks, replays what it peeked) and `UDPSession`; both resolve the destination when a rule asks |
| `core/relay` | `relay.Stream` copies both ways and carries half-close; `relay.Datagrams` moves packets between a client and its UDP session |
| `core/outbound` | the proxy outbound (dialer stack + proxy client; UDP too when the protocol frames it in streams), freedom and the delay test |
| `core/outbound/group` | the outbound groups `urltest`, `fallback` and `selector` |
| `core/net/udp/session` | one UDP session: one datagram per outbound, replies merged, closed on silence |
| `core/net/udp/resumable` | keeps a UDP session after its stream is lost and gives it to the stream that comes back with the same Global ID |
| `core/net/udp/nat` | freedom's UDP: which local socket carries each destination, and which senders may reply (RFC 4787) |
| `core/logging` | eight RFC 5424 levels over `log/slog`, fanned out to every output, the live subscription hub and the sampler |
| `core/logging/sink` | the outputs: stderr, file, memory and syslog, each a `logging.Output` |
