# Shared helper packages

Code several modules need that is not part of the contract lives under
`shared/`, one concept per package. Modules may import these, `spec` and
`config/types`, and never another module. A package is added only once two
real modules need it:

| Package | Concept | Used by |
| --- | --- | --- |
| `shared/socksaddr` | the RFC 1928 address codec | `socks5`, `trojan` |
| `shared/vmessaddr` | the V2Ray family's address codec | `vless`, `muxcool` |
| `shared/muxcool` | Mux.Cool and XUDP over one established stream, both ends | `vless` |
| `shared/delayedrequest` | a proxy request sent with the first payload, or alone after a delay | `trojan`, `vless` |
| `shared/websocket/handshake` | the HTTP/1.1 WebSocket upgrade handshake | `ws`, `httpupgrade` |
| `shared/originalsourceip` | which client address a forwarding header names, and whether to believe it | `ws`, `httpupgrade` |
| `shared/streamdeadline` | binds a stream to a handshake's context | `socks5`, `http`, `ws`, `httpupgrade` |
| `shared/tlsclienthello` | ClientHello reassembly and the SNI | sniffer `tls`, `fragment` |
| `shared/dnsstream` | length-framed DNS over one reused stream | DNS `tcp`, `dot` |
| `shared/controlcharacter` | whether text holds a control character | `trojan`, `socks5`, `http` |
| `shared/httpstatusranges` | HTTP status codes and ranges written as text | `config/types`, core |
| `shared/lru` | a bounded least-recently-used cache | core |
