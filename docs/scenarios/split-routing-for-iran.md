# Send Iranian sites direct

A client that sends Iranian destinations straight out, blocks ads and sends the rest through the proxy. Before you start, read [what these scenarios assume](index.md).

Routing reads [datasets](../configuration/datasets.md) from V2Ray's `geosite.dat` and `geoip.dat`; put both next to the config file. The rules run in order and the first that decides wins. The DNS rules keep Iranian names on a domestic server, so they resolve to local addresses.

```json [client.json]
{
  "version": 1,
  "log": { "level": "info", "outputs": [{ "type": "stderr" }] },
  "datasets": [
    {
      "tag": "ads",
      "source": { "file": "geosite.dat" },
      "format": { "type": "geodata", "kind": "domain", "category": "category-ads-all" }
    },
    {
      "tag": "ir-domains",
      "source": { "file": "geosite.dat" },
      "format": { "type": "geodata", "kind": "domain", "category": "category-ir" }
    },
    {
      "tag": "ir-ips",
      "source": { "file": "geoip.dat" },
      "format": { "type": "geodata", "kind": "ip", "category": "ir" }
    }
  ],
  "dns": {
    "servers": [
      {
        "tag": "domestic",
        "type": "udp",
        "settings": { "server": "178.22.122.100" },
        "outbound": "direct"
      },
      {
        "tag": "remote",
        "type": "doh",
        "settings": { "server": "8.8.8.8", "host": "dns.google" },
        "tls": { "server_name": "dns.google" },
        "outbound": "proxy"
      }
    ],
    "rules": [{ "match": { "domain_in_dataset": ["ir-domains"] }, "server": "domestic" }],
    "default_server": "remote"
  },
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
      "dns_server": "domestic",
      "transport": [{ "type": "tcp" }, { "type": "tls" }],
      "protocol": { "type": "trojan", "settings": { "password": "change me" } }
    },
    { "tag": "direct", "protocol": { "type": "freedom" } }
  ],
  "routing": {
    "rules": [
      {
        "match": { "domain_in_dataset": ["ads"] },
        "action": { "type": "block" }
      },
      {
        "match": { "network": "udp", "port": [443] },
        "action": { "type": "block" }
      },
      {
        "match": {
          "any": [
            { "domain_in_dataset": ["ir-domains"] },
            { "domain_suffix": ["ir"] },
            { "ip_is_private": true }
          ]
        },
        "action": { "type": "route", "settings": { "outbound": "direct" } }
      },
      {
        "match": {},
        "action": { "type": "resolve" }
      },
      {
        "match": { "ip_in_dataset": ["ir-ips"] },
        "action": { "type": "route", "settings": { "outbound": "direct" } }
      }
    ],
    "default_action": { "type": "route", "settings": { "outbound": "proxy" } }
  }
}
```

- Blocking UDP port 443 refuses QUIC, so browsers fall back to TCP, which these rules can handle.
- The `resolve` rule looks a domain up so the next rule can match its addresses. It never changes the destination.
- `dns_server: "domestic"` on the proxy outbound resolves the server's own name without going through the proxy.
- The `domestic` address above is an example; use a resolver you trust.
- Without `geosite.dat` and `geoip.dat`, `check` fails and names the missing file.

See [Routing](../configuration/routing/index.md), [Datasets](../configuration/datasets.md) and [DNS](../configuration/dns/index.md).
