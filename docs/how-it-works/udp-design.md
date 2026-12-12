# UDP design

UDP has no connection, so one client flow can reach many destinations, each
possibly through a different outbound. Three pieces share the work:

- **The handler routes.** For each packet the relay asks the handler which outbound
  to use. The handler caches the answer per destination for the life of the UDP
  session (`udpSessionRoutingCache`), so the router is asked once per new
  destination. A block is cached like any decision; failed routing is not.
- **The session holds sockets.** One `session.Session` per client flow, created by
  the handler. For each outbound the flow reaches it opens one datagram, merges
  replies from all of them, and closes everything together. It routes nothing.
- **The NAT sits behind freedom.** `nat.Datagram` decides which local socket carries
  each destination and which senders may reply, using RFC 4787 mapping and
  filtering. Replies to a domain are reported back under the domain the client used.
- **A proxy outbound frames UDP in a stream.** For Trojan and VLESS,
  `CreateDatagram` dials the server through the stack and returns a `Datagram`
  framed inside a stream. A protocol that names the destination in every datagram
  (Trojan, XUDP) needs one stream per session; one that names it once (plain VLESS)
  gets one stream per destination. The client says which with
  `DatagramDestinationIsWritten`.

Because each [UDP session](glossary.md#udp-session) has its own NAT, two clients never receive each other's
replies. Silence ends everything: see [Timeouts](../configuration/shared/timeouts.md#idle).

[![What one UDP session is made of](../assets/diagrams/udp-session-structure.excalidraw.svg)](../assets/diagrams/udp-session-structure.excalidraw.svg)
