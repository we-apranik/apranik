# Install and run

::: info Pre-release
There is no release yet: no download, no package, no version number. You build
`apranik` from source, and the command line and config file can still change.
:::

You need Go 1.27 or newer; `go build` fetches the two dependencies.

```sh
git clone https://github.com/we-apranik/apranik.git
cd apranik
go build -o apranik ./cmd/apranik
```

Check the build:

```sh
./apranik version
```

```text
apranik dev
  go        go1.27.1
  platform  linux/amd64
  revision  baa0eb10ca4b29386d7a92b6a8b81e0d3982028d

  Base stream transports        tcp
  Overlay stream transports     fragment, httpupgrade, proxy_protocol, tls, ws
  Base datagram transports      udp
  Stream proxies                http, socks5, trojan, vless
  Datagram over stream proxies  trojan, vless
  Sniffers                      http, tls
  Stream DNS servers            doh, dot, tcp
  Datagram DNS servers          udp
  APIs                          clash
```

The output lists the version, the Go version, the platform and every module built
in: transports, [proxy protocols](../how-it-works/glossary.md#proxy-protocol), [sniffers](../how-it-works/glossary.md#sniffer), DNS servers and APIs. Yours shows your own
platform and revision. `apranik modules` lists them with a one-line description of each.

## Platforms

The tests run on Linux (amd64) only. The command builds without changes for Linux
(amd64, arm64), macOS (Intel, Apple silicon), Windows, Android and FreeBSD, but
only Linux is tested, so report problems on the others.

The binary reads one JSON config file. The next page writes a first one.
`apranik help` lists every command.
