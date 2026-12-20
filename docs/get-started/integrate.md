---
description: "How a client app or server panel embeds Apranik: what it provides, what the app must do, and the steps from build to control."
---

# Integrate Apranik

For developers of a client app or a server panel. Apranik is the engine: your app
provides the interface and the config file, runs the `apranik` binary and, if it
wants, controls it through an API.

::: info Pre-release
There is no release yet. The command line, the config file format and the Clash API
can still change, so build a specific commit and test an upgrade before shipping it.
:::

## What the app still does

Know this first, before deciding whether Apranik fits your app.

| Your app needs | Apranik today |
| --- | --- |
| A system-wide VPN (Android `VpnService`, a TUN device) | Not built. Apranik listens on a local SOCKS5 and HTTP port (`mixed`). A TUN layer in your app, or in another tool, has to feed that port. |
| To import a share link or a subscription (`vless://…`) | Not read. Apranik reads only its [JSON config file](../configuration/index.md); your app converts links to it. |
| A user interface | None. Apranik has no GUI. |
| To run as a child process | Works where the platform lets an app start one. iOS does not; there the Go packages are the only way in, and they are not documented as a stable interface yet. |
| Per-user traffic totals, for quotas | Counted inside, not yet readable over the API. `GET /connections` shows each live connection's user and bytes. |
| Users that survive a restart | Users added through the API are not saved. Your panel keeps them and writes them to the config file. |

## 1. Build and ship

Build the binary for each platform you ship: `go build -o apranik ./cmd/apranik`,
with `GOOS` and `GOARCH` set. [Install and run](install.md) lists which platforms
build and which are tested. Pin the commit; `apranik version` prints it.

## 2. Generate the config

Write the JSON file from your app's settings. The [configuration
reference](../configuration/index.md) describes every key, and the
[scenarios](../scenarios/index.md) are complete files to start from.

- Run `apranik check -config file.json` on every generated file before starting
  it. It builds everything without dialing, lists each problem with its location,
  and exits `1` if there is one. Show the problems to the user or your logs.
  `-ports` also finds a port that is already in use.
- Unknown keys are refused, so a misspelled key is an error, not a silent
  default. Set `min_core` so an older build asks for an upgrade.
- `apranik modules` lists what a build supports. Use it before offering a
  protocol.
- Keep `geosite.dat` and `geoip.dat` next to the config file; a relative
  [dataset](../configuration/datasets.md) path is relative to it.
- Give the API and the local inbound a free port you choose, on `127.0.0.1`.

## 3. Start it

```sh
apranik run -config /path/to/config.json
```

The file can also be an `http(s)` URL. If the config has errors or a port cannot be
bound, `run` prints why and exits `1`.

To know that it is serving, do not read a log line: the text can change, and a
config with no log outputs prints nothing. Add a [Clash API](../configuration/api/clash.md)
and poll `GET /` with the secret until it answers. APIs start last, after every
inbound is listening, so an answer means the proxy port is open.

## 4. Control it

The Clash API follows Mihomo's shapes, so a Clash dashboard can show it. Put it on a
loopback address with a long `secret`, and send `Authorization: Bearer <secret>`
with every request. [Every endpoint](../configuration/api/clash-endpoints.md) is
listed; the ones an app uses most:

| To | Call |
| --- | --- |
| Show speed and totals | `GET /traffic` |
| List live connections | `GET /connections` |
| Close connections | `DELETE /connections`, `DELETE /connections/{id}` |
| Switch servers | `PUT /proxies/{name}` on a [selector](../configuration/outbound/selector.md) |
| Test servers | `GET /proxies/{name}/delay`, `GET /group/{name}/delay` |
| Add or remove users | `POST` and `DELETE /inbounds/{tag}/users` |
| Reload the config | `POST /reload` |

## 5. Reload and stop

- **Reload:** `SIGHUP`, or `POST /reload`, reads the file again. A file with errors
  is reported and the old config keeps serving. A good file restarts everything,
  including the API, so open streams (`/traffic`, `/logs`) end and your app
  reconnects. The statistics count from zero.
- **Stop:** `SIGINT` or `SIGTERM` closes the connections and exits `0`.
- **Crash:** `run` does not restart itself. Your app watches the process and
  restarts it.

## 6. Logs

Logs go where the [`log`](../configuration/log.md) section says, and nowhere if it
has no outputs. A program that reads them should use `logfmt` or `json` on
`stderr`, or a file. `GET /logs` streams the same records, so a UI needs no file.

## 7. Upgrades

The config format may change while there is no release. Keep your generator and
the binary in step, run `check` with the new binary against the files your app
wrote, and use `min_core` to refuse an old binary.

## Other ways in

The Go packages can be used as a library, but the binary and its config file are
the main interface. To add a protocol or transport to Apranik instead, start from
[Contribute](../contribute/index.md).
