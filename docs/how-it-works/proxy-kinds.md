# Proxy kinds

What sits below a protocol (its underlying [carrier](glossary.md#carrier)) and what it
returns above (its payload) are independent, so there are three shapes:

| Kind | Below (underlying) | Above (payload) | Example |
| --- | --- | --- | --- |
| `StreamProxyModule` | `Stream` | `Stream` | SOCKS5, HTTP and Trojan CONNECT (implemented) |
| `DatagramOverStreamProxyModule` | `Stream` | `Datagram` | Trojan and VLESS UDP (implemented) |
| `DatagramProxyModule` | `Datagram` | `Datagram` | Shadowsocks UDP (none implemented) |

[![The three proxy shapes: StreamProxyModule takes an underlying Stream and returns a Stream (SOCKS5, HTTP, Trojan and VLESS TCP); DatagramOverStreamProxyModule takes a Stream and returns a Datagram (Trojan UDP, VLESS UDP and XUDP); DatagramProxyModule takes a Datagram and returns a Datagram (none yet).](../assets/diagrams/proxy-shapes.excalidraw.svg)](../assets/diagrams/proxy-shapes.excalidraw.svg)

## What "none implemented" means for you

No module fills `DatagramProxyModule` yet, so:

- An inbound with `network: "udp"` is refused by `apranik check`. UDP reaches
  Apranik only through a stream inbound: SOCKS5's UDP ASSOCIATE, or Trojan and
  VLESS UDP carried in their stream.
- An outbound carries UDP only through a protocol that frames it in a stream
  (Trojan, VLESS), through SOCKS5's UDP ASSOCIATE (a control stream and a second
  socket), or straight out through `freedom`.
- Protocols that send datagrams on their own, such as Shadowsocks UDP, Hysteria and
  TUIC, are not supported. The kind is in the contract so a module can fill it
  later without a change to `spec`.

A [proxy protocol](glossary.md#proxy-protocol) never opens a connection. It is handed an underlying stream or
datagram and returns a payload ("wrapper, not pump"); core runs the copy loop.
A server's `Accept*` may return `ErrFallbackRequested` for a request that is not
its protocol, before writing anything; core then replays the request to the
inbound's fallback.
