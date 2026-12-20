---
description: "Start Apranik, know when it is serving, reload, stop and read its logs."
---

# Run it

## Start

```sh
apranik run -config /path/to/config.json
```

The file can also be an `http(s)` URL. If the config has errors or a port cannot be
bound, `run` prints why and exits `1`.

To know that it is serving, do not read a log line: the text can change, and a
config with no log outputs prints nothing. Add a [Clash API](../../configuration/api/clash.md)
and poll `GET /` with the secret until it answers. APIs start last, after every
inbound is listening, so an answer means the proxy port is open.

## Reload and stop

- **Reload:** `SIGHUP`, or `POST /reload`, reads the file again. A file with errors
  is reported and the old config keeps serving. A good file restarts everything,
  including the API, so open streams (`/traffic`, `/logs`) end and your app
  reconnects. The statistics count from zero.
- **Stop:** `SIGINT` or `SIGTERM` closes the connections and exits `0`.
- **Crash:** `run` does not restart itself. Your app watches the process and
  restarts it.

## Logs

Logs go where the [`log`](../../configuration/log.md) section says, and nowhere if it
has no outputs. A program that reads them should use `logfmt` or `json` on
`stderr`, or a file. `GET /logs` streams the same records, so a UI needs no file.
