# Architecture

Apranik is a few layers. Each one imports only the layers below it, and the
bottom layer, `spec`, imports nothing from the project. Terms such as module,
carrier, overlay transport and proxy protocol are defined in the
[glossary](glossary.md).

[![Layers and import direction: cmd/apranik imports config, config imports core, core's registry names the modules, modules may import shared helper packages, and everything implements or uses spec. Every layer imports spec directly; spec imports nothing from the project. Modules also use config/types for shared JSON values.](../assets/diagrams/architecture-overview.excalidraw.svg)](../assets/diagrams/architecture-overview.excalidraw.svg)


| Layer | Holds | May import |
| --- | --- | --- |
| `spec` | the module contract: interfaces, the address types (with their constructors) and the sentinel errors; no state | nothing from the project |
| `shared/*` | helper code two or more modules need that is not contract, one concept per package | `spec` and the standard library |
| `module/*` | transports, proxy protocols, sniffers, DNS servers and APIs, one folder each | `spec`, `shared/*`, and `config/types` for shared JSON values; never another module |
| `core/*` | registry, building, routing, relaying, UDP sessions and NAT, logging; `core/component` declares the roles core's parts play for each other | `spec`, `shared/*` and modules |
| `config` | the JSON config file → `blueprint.Blueprint` | `spec`, `core` |
| `cmd/apranik` | the standalone command | everything above |

## The contract

[![What spec declares: the module contract. Carriers: Stream and Datagram, with PeekableStream and ResolvedWriter. Addresses: Endpoint and Destination, and the Resolver the base transports use. Transport kinds: base stream and datagram transports create, overlay transports wrap (WrapClientStream and WrapServerStream with the transport metadata); implemented are tcp, udp, tls, ws, httpupgrade, fragment and proxy_protocol. Proxy kinds: StreamProxyModule, DatagramOverStreamProxyModule and DatagramProxyModule (none yet), one module registered once for the kinds it fills, with optional UserManager, MuxCoolConfigurable and ProxyRequestTimingConfigurable. Also the sniffer kind with its SniffResult, the DNS server kinds, the API kind, Metadata, the UDP ASSOCIATE and fallback hand-offs, Config and Info on every kind, and the sentinel errors.](../assets/diagrams/spec-contract.excalidraw.svg)](../assets/diagrams/spec-contract.excalidraw.svg)

[`spec/`](https://github.com/we-apranik/apranik/tree/main/spec) is the
module contract, one package split into a file per group (`doc.go` lists
them). It holds interfaces, sentinel errors and value types with their
constructors, and no state. Its groups, one page each:

- [Carriers, addresses and metadata](carriers-and-addresses.md): what layers hand each other, a [stream or a datagram](glossary.md#carrier)
- [Transport kinds](transport-kinds.md), and how a stack is composed: a [base transport](glossary.md#base-transport) makes a connection, an [overlay transport](glossary.md#overlay-transport) wraps one
- [Proxy kinds](proxy-kinds.md): the three shapes a [proxy protocol](glossary.md#proxy-protocol) can take, by the carrier it reads and the one it returns
- [Sniffers, DNS servers and APIs](sniffers-dns-servers-and-apis.md)
- [Modules and the registry](modules-and-the-registry.md)
- [Shared helper packages](shared-helper-packages.md)

## Inside core

- [From config file to running core](config-to-running-core.md)
- [Core packages](core-packages.md): what each package owns
- [UDP design](udp-design.md)
- [Blueprint](blueprint.md)
- [Builder and startup](builder-and-startup.md)
- [Component roles](component-roles.md)
- [Inbound](inbound.md)
- [Handler](handler.md)
- [Router](router.md)
- [Datasets](datasets.md)
- [Sniffing](sniffing.md)
- [DNS resolver](dns-resolver.md)
- [Relay](relay.md)
- [Outbounds](outbounds.md)
- [Outbound groups](outbound-groups.md)
- [UDP sessions](udp-sessions.md)
- [NAT](nat.md)
- [Resumable UDP sessions](resumable-udp-sessions.md)
- [Statistics](statistics.md)
- [Logging](logging.md)
- [APIs and the core provider](apis.md)
- [Request lifecycle](request-lifecycle.md): one connection, end to end

## Package dependency graph

Drawn from `go list`, showing only direct edges between core packages. Packages
nearly everything imports (`spec`, `core/logging`, `core/component`, `core/stats`)
are left out.

[![Which packages import which: cmd/apranik/cli at the top imports config and core; core packages import down through builder, inbound, handler, router and relay to the leaf packages. module/* and shared/* sit below and are imported by core/registry. Modules never import core or each other.](../assets/diagrams/package-dependencies.excalidraw.svg)](../assets/diagrams/package-dependencies.excalidraw.svg)

Three edges worth knowing: `core/builder` imports `module/transport/base/udp`
directly, to open SOCKS5 associate sockets without a registry lookup, and
`module/transport/base/tcp`, because a fallback is always dialed over plain TCP;
`cmd/apranik/cli` imports the router and handler because it wires them
together.
