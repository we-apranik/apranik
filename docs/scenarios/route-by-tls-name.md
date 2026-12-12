# Route by the name inside TLS

A client that decides by the real server name, even when an app connected by IP address. Before you start, read [what these scenarios assume](index.md).

Many apps give a SOCKS5 proxy only an IP. A [`sniff`](../configuration/routing/sniffing.md) action reads the start of the connection and learns the name in the TLS ClientHello (or the HTTP `Host`), so later rules can match it. The destination is never rewritten: the connection still goes to the address the app chose.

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
      "protocol": { "type": "trojan", "settings": { "password": "change me" } }
    },
    { "tag": "direct", "protocol": { "type": "freedom" } }
  ],
  "routing": {
    "rules": [
      {
        "match": { "port": [22] },
        "action": { "type": "route", "settings": { "outbound": "proxy" } }
      },
      {
        "match": { "network": "tcp" },
        "action": {
          "type": "sniff",
          "settings": {
            "sniffers": [{ "type": "tls" }, { "type": "http" }],
            "timeout": "300ms"
          }
        }
      },
      {
        "match": { "domain_suffix": ["ads.example.net", "tracker.example.org"] },
        "action": { "type": "block" }
      },
      {
        "match": { "domain_suffix": ["ir"] },
        "action": { "type": "route", "settings": { "outbound": "direct" } }
      }
    ],
    "default_action": { "type": "route", "settings": { "outbound": "proxy" } }
  }
}
```

- The SSH rule comes before `sniff`: an SSH client waits for the server to speak first, so sniffing it would wait the full `timeout`.
- Domain rules read the sniffed name first, else the destination's own domain, so they also work for apps that send a name.
- Nothing is sniffed unless a `sniff` rule matched. UDP is not sniffed.
- With Encrypted Client Hello there is no name to read; the rule falls to the next one.
