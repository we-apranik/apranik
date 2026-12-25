# Carriers, addresses and metadata

The values every layer hands to the next, all declared in `spec`.

## Carriers

There are two, and only two:

- `Stream`: `net.Conn` plus `CloseWrite() error`. Half-close is part of the
  contract; a [carrier](glossary.md#carrier) that cannot signal it returns `ErrNoHalfClose` instead of
  leaving a caller hanging.
- `Datagram`: `ReadFrom` / `WriteTo` with message boundaries kept, addressed by
  `Destination`.

`PeekableStream` adds `Peek` and `PeekExactly` to a `Stream`; core implements it
(`core/net/peekable`) and hands it to protocols that need to look before they
read. `ResolvedWriter` is an optional capability of a `Datagram` that resolves
domains itself.

A substrate with no server initiative, such as a DNS tunnel, builds a `Stream`
internally.

## Addresses

`Endpoint` is an IP and a port, already resolved. `Destination` is
exactly one of a domain or an IP, plus a port. A domain stays a domain until the
[base transport](glossary.md#base-transport), which is the only layer that resolves, through the
`spec.Resolver` core hands it: `core/dns`, which picks a DNS server by rule and
caches answers.

## Metadata and core-facing declarations

`Metadata` (network, destination, source, inbound
tag, user, sniff result), and for SOCKS5's second socket
`UDPAssociateSocketFunc` plus the optional `UDPAssociateServer` a proxy server
implements to receive it, and `UDPAssociateClient` for the outbound side
(both embed `UDPAssociateSocketSetter`). `Router`, `TrafficHandler`, `Inbound` and `Outbound`
are not module contract: modules never use them, so they live in
`core/component`.
