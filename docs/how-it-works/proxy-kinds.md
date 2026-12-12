# Proxy kinds

What sits below a protocol (its underlying [carrier](glossary.md#carrier)) and what it
returns above (its payload) are independent, so there are three shapes:

| Kind | Below (underlying) | Above (payload) | Example |
| --- | --- | --- | --- |
| `StreamProxyModule` | `Stream` | `Stream` | SOCKS5, HTTP and Trojan CONNECT (implemented) |
| `DatagramOverStreamProxyModule` | `Stream` | `Datagram` | Trojan and VLESS UDP (implemented) |
| `DatagramProxyModule` | `Datagram` | `Datagram` | Shadowsocks UDP (none implemented) |

[![The three proxy shapes: StreamProxyModule takes an underlying Stream and returns a Stream (SOCKS5, HTTP, Trojan and VLESS TCP); DatagramOverStreamProxyModule takes a Stream and returns a Datagram (Trojan UDP, VLESS UDP and XUDP); DatagramProxyModule takes a Datagram and returns a Datagram (none yet).](../assets/diagrams/proxy-shapes.excalidraw.svg)](../assets/diagrams/proxy-shapes.excalidraw.svg)

A [proxy protocol](glossary.md#proxy-protocol) never opens a connection. It is handed an underlying stream or
datagram and returns a payload ("wrapper, not pump"); core runs the copy loop.
A server's `Accept*` may return `ErrFallbackRequested` for a request that is not
its protocol, before writing anything; core then replays the request to the
inbound's fallback.
