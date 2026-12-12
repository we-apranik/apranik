# Transport kinds

A [base transport](glossary.md#base-transport) creates connections; an overlay wraps them.
A stream overlay works on one stream at a time: it builds a client and a server
once, and each wraps one connection:

| Kind | Methods |
| --- | --- |
| `BaseStreamTransportModule` | `NewStreamDialer`, `NewStreamListener` |
| `OverlayStreamTransportModule` | `NewStreamOverlayClient` → `WrapClientStream`, `NewStreamOverlayServer` → `WrapServerStream` |
| `BaseDatagramTransportModule` | `NewDatagramDialer`, `NewDatagramListener` |
| `OverlayDatagramTransportModule` | `WrapDatagramDialer`, `WrapDatagramListener` |

## Stack composition

A transport stack is written base first, then overlays outward from the wire.
Only the base makes a dialer or listener. Each stream overlay wraps one
connection at a time,
so the builder composes a stack without knowing what any layer is:

- **Outbound.** The builder asks the base for a dialer and each overlay for its
  client, and joins them into one `StreamDialer`: dial through the base, then
  `WrapClientStream` in stack order. Each layer bounds its own part: `tcp` with
  its `dial_timeout`, each overlay with its own `handshake_timeout`.
- **Inbound.** The listener is the base alone. `core/inbound` accepts, counts the
  connection against `max_tcp_connections`, and starts a goroutine for it; there it
  runs each overlay's `WrapServerStream`, then the proxy server, each within its
  own `handshake_timeout`. A client that stalls a TLS handshake holds up
  only its own goroutine.

[![How the builder composes a stack. Inbound, reading up from the wire: the client connection, the tcp listener, the overlays' WrapServerStream in the connection's goroutine, the proxy server returning the payload and Metadata, then the handler. Proxy outbound, writing down: the proxy client's RequestStream, the overlays' WrapClientStream in stack order, then the tcp dialer to the proxy server.](../assets/diagrams/stack-composition.excalidraw.svg)](../assets/diagrams/stack-composition.excalidraw.svg)

[![Stream overlays run per connection: the accept loop only accepts, takes a max_tcp_connections slot and starts a goroutine. That goroutine runs the tls and ws server sides and the proxy server, each within its own handshake_timeout, then the handler. A silent client holds only its own goroutine. Fallback replays what came through the overlays. On an outbound the same layers run after tcp dials.](../assets/diagrams/overlay-per-connection.excalidraw.svg)](../assets/diagrams/overlay-per-connection.excalidraw.svg)

Protocols that carry many streams over one connection (HTTP/2, gRPC) do not fit
this shape and will get their own kind. Datagram overlays
still wrap dialers and listeners; none exists yet.
