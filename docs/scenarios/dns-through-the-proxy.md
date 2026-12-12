# Resolve names through the proxy

A client whose DNS queries are encrypted and leave through the proxy, so the network never sees them. Before you start, read [what these scenarios assume](index.md).

A DNS server has its own `outbound`. Here a `doh` server (DNS over HTTPS) goes through the proxy, with a second `udp` server direct, used for the proxy's own name. The proxy's own name cannot be resolved through the proxy, so `dns_server` points it at one that goes direct.

```json [client.json]
{
  "version": 1,
  "log": { "level": "info", "outputs": [{ "type": "stderr" }] },
  "dns": {
    "servers": [
      {
        "tag": "secure",
        "type": "doh",
        "settings": { "server": "1.1.1.1", "host": "one.one.one.one" },
        "tls": { "server_name": "one.one.one.one" },
        "outbound": "proxy"
      },
      {
        "tag": "bootstrap",
        "type": "udp",
        "settings": { "server": "9.9.9.9" },
        "outbound": "direct"
      }
    ],
        "default_server": "secure",
    "ip_versions": "prefer_ipv4",
    "cache": { "serve_stale": { "enabled": true } }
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
      "dns_server": "bootstrap",
      "transport": [{ "type": "tcp" }, { "type": "tls" }],
      "protocol": { "type": "trojan", "settings": { "password": "change me" } }
    },
    { "tag": "direct", "protocol": { "type": "freedom" } }
  ],
  "routing": {
    "default_action": { "type": "route", "settings": { "outbound": "proxy" } }
  }
}
```

- The proxy's own name, `proxy.example.com`, is resolved by `bootstrap` (its `dns_server`), which goes direct. Resolved through `secure`, it would need the proxy to find the proxy: a loop.
- `serve_stale` answers from an expired cache entry while it refreshes, so a slow lookup does not stall a page.
- A browser using its own DNS over HTTPS bypasses this; turn that off in the browser.
- Every connection through the proxy sends the destination name to the proxy server anyway, so this hides queries from the local network and not from the server.

See [DNS](../configuration/dns/index.md) and [DNS over HTTPS](../configuration/dns/doh.md).
