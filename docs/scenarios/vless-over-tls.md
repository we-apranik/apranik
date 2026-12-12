# Run VLESS over TLS

A VLESS server that answers probes like an ordinary website, and a client that reaches it. Before you start, read [what these scenarios assume](index.md).

VLESS does not encrypt, so it always runs over [`tls`](../configuration/transport/tls.md). A request from an unknown client is replayed to the inbound's [`fallback`](../configuration/inbound/index.md#fallback), here a local web server, so a probe sees a site.

:::tabs
== Server

```json [server.json]
{
  "version": 1,
  "log": { "level": "info", "outputs": [{ "type": "stderr" }] },
  "inbounds": [
    {
      "tag": "vless-in",
      "listen": "0.0.0.0",
      "port": 443,
      "network": "tcp",
      "transport": [
        { "type": "tcp" },
        {
          "type": "tls",
          "settings": {
            "certificates": [
              {
                "certificate_file": "/etc/apranik/cert.pem",
                "key_file": "/etc/apranik/key.pem"
              }
            ]
          }
        }
      ],
      "protocol": {
        "type": "vless",
        "settings": {
          "users": [
            { "name": "alice", "uuid": "b831381d-6324-4d53-ad4f-8cda48b30811" }
          ]
        }
      },
      "fallback": { "server": "127.0.0.1", "server_port": 8080 }
    }
  ],
  "outbounds": [{ "tag": "direct", "protocol": { "type": "freedom" } }]
}
```

== Client

```json [client.json]
{
  "version": 1,
  "log": { "level": "info", "outputs": [{ "type": "stderr" }] },
  "inbounds": [
    {
      "tag": "local",
      "listen": "127.0.0.1",
      "port": 1080,
      "network": "tcp",
      "transport": [{ "type": "tcp" }],
      "protocol": {
        "type": "mixed",
        "settings": { "socks5": { "udp_relay": true }, "http": {} }
      }
    }
  ],
  "outbounds": [
    {
      "tag": "proxy",
      "server": "proxy.example.com",
      "server_port": 443,
      "transport": [{ "type": "tcp" }, { "type": "tls" }],
      "protocol": {
        "type": "vless",
        "settings": { "uuid": "b831381d-6324-4d53-ad4f-8cda48b30811" }
      }
    }
  ]
}
```

:::

- Make a UUID with `uuidgen`. The user's `name` is Apranik's own, for routing, statistics and logs.
- Run any web server on `127.0.0.1:8080`; that is what a probe sees.
- The client's `tls` sends a Chrome ClientHello by default (`fingerprint`).
- UDP goes as XUDP by default, which is what Xray's and sing-box's clients and servers speak.

See [VLESS](../configuration/protocol/vless.md) for every setting.
