# Resumable UDP sessions

`core/net/udp/resumable` keeps a [UDP session](udp-sessions.md) alive after its stream is lost. A client that reconnects with the same XUDP Global ID gets the session back, so its sockets and the source port the destination sees stay the same.

The ID is eight bytes the client writes in [Mux.Cool's XUDP](mux-cool.md); the VLESS server returns it in `Metadata.XUDPGlobalID`. It is on when the inbound's `muxcool.udp.xudp.global_id` is enabled; `hold_time` is 60 seconds by default (PROVISIONAL, as Xray's).

## How it works

`Registry` maps `Key{User, GlobalID}` to a stand-in `Datagram` (the user is in the key so another user cannot take a session by reading the ID). The [handler](handler.md) calls `Connect(key, clientDatagram)` at the start of `HandleDatagram`.

1. **New key.** `Connect` returns a stand-in around the stream. The handler uses it as the client datagram; relay, session and statistics are unchanged.
2. **Known key.** The new stream attaches to the existing stand-in, closing the old stream if still open (takeover). `Connect` returns `resumed = true` and a channel that closes when that stream stops being the session's. The handler waits on it and returns; the first call keeps relaying.
3. **Stream lost.** A read error other than `io.EOF` or `ErrMessageTooLong` starts the hold: the stream is dropped, a timer starts, and the reader waits. Sockets and NAT stay open.
4. **Clean end.** `io.EOF` (the client's End) closes the session at once. Xray holds after an End; Apranik does not.
5. **Hold ran out.** The timer closes the stand-in with `io.EOF`.
6. **Writes while held** are dropped and reported as success; an error would end the session the hold keeps. Only `ErrMessageTooLong` is returned.

`muxcool` reports a main connection that ends with sub-connections open as `io.ErrUnexpectedEOF`, so a cut counts as lost.

**Accepted costs:** a resumed session holds two `max_udp_sessions` slots while live; the live entry keeps the first source address; held sessions are not capped (as in Xray); replies while held are dropped.

## Source

| Where | What |
| --- | --- |
| `core/net/udp/resumable/resumable.go` | `Registry`, `Key`, stand-in `Datagram` |
| `core/route/handler/handler.go` | `HandleDatagram` calls `Connect` |
| `cmd/apranik/cli/serve.go` | Sets `ResumeUDPSessions` and hold time from `muxcool` |
| `shared/muxcool` | Reads and writes the ID |

## Rules and checklist

- The module only writes and reads the eight bytes; core owns key, registry and hold.
- A zero ID means none.
- The stand-in never returns an error from `WriteTo` for a lost stream.
- A closed stand-in removes itself from the registry.
- Test under `-race`: takeover while reading, hold expiry, End during a hold, two users with one ID.
