# Sniffing

[Sniffing](glossary.md#sniffer) looks at the first bytes of a stream to find what the client never named, such as the domain in a TLS ClientHello, so routing can match it. It runs only when a routing rule asks, only for TCP, and never changes the destination. Three parts share it: `core/net/peekable` (a stream you can look into), `core/sniff` (the loop) and the handler's informant (when).

## When it runs

A rule with the `sniff` action carries sniffers and an optional timeout. When the [router](router.md#routing) reaches it and the match holds, it calls `informant.Sniff`:

1. Only the first call works; later ones return the same result, so a second `sniff` rule is free.
2. `informant.Stream` wraps the stream in a `peekable.Stream` now, not before. An unsniffed connection is relayed untouched.
3. `sniff.Recognise` peeks and runs the sniffers; the result goes to `Metadata.Sniffed` for later rules.
4. The handler relays from `StreamToRelay()`, which replays the peeked bytes first, so the outbound gets the whole payload.

A UDP session's informant never sniffs. UDP and QUIC sniffing is not built.

## The loop

`sniff.Recognise(stream, sniffers, timeout)` bounds its wait with a read deadline: `timeout`, default 300 ms (PROVISIONAL). A stream without read deadlines is not sniffed, since nothing would bound the wait.

1. Peek one byte more than seen; the stream reads ahead, so a first message usually lands in one pass.
2. Give the prefix to each undecided sniffer; the first `SniffResult` wins.
3. `spec.ErrSniffNeedMoreData` keeps a sniffer for the next pass; any other error drops it. With none left, the result is nil. A peek error (deadline, full buffer) also ends with nil.

The deadline is cleared on return. A sniffer only trims what it reads.

## The peekable stream

`peekable.Stream` wraps a `spec.Stream` and buffers reads up to `MaxBufferedBytes` (16 KiB); more gives `ErrBufferFull`.

- **`Peek(n)`** may read ahead, offering room for at least 4 KiB or twice `n`, since a read returns what has arrived without waiting to fill it.
- **`PeekExactly(n)`** never reads past `n`. A proxy server's `Associate` gets core's own stream, so nothing may stay buffered beyond what was inspected; `mixed` uses it for its first byte.
- **`Read`** returns buffered bytes first, then reads through. Deadlines and `CloseWrite` pass to the underlying stream.

**Recording.** `NewRecordingStream` also keeps every byte read, so a refused handshake can be replayed for the [fallback](inbound.md#refusals-and-the-fallback): `Rewind` goes back to the start. Past 16 KiB the bytes are gone and `Rewind` returns `ErrNotRewindable`, so the connection is closed, not forwarded. `StopRecording` drops them once the handshake is accepted.

## Source

- [core/sniff](https://github.com/we-apranik/apranik/tree/main/core/sniff): `sniff.go`
- [core/net/peekable](https://github.com/we-apranik/apranik/tree/main/core/net/peekable)
- [core/route/informant](https://github.com/we-apranik/apranik/tree/main/core/route/informant)
- Sniffers are modules under `module/sniffer`; the contract is `spec.Sniffer`.

## Rules and checklist

- On demand only: nothing is sniffed unless a `sniff` action matched.
- Never rewrite `Metadata.Destination`; a sniffed name only feeds rules.
- Consume nothing: the relay replays what was peeked.
- A read deadline is the only bound; the buffer is 16 KiB.
- `peekable` serves sniffing and the fallback: keep both test sets passing.
- The first-bytes path is hot: read the [performance guide](../contribute/build-with/performance.md) and quote benchmarks.
- UDP sniffing would be a new informant behaviour: the owner decides.
