# Run behind a load balancer

A Trojan server behind HAProxy or nginx that sends the PROXY protocol, so Apranik sees each client's real address. Before you start, read [what these scenarios assume](index.md).

The balancer passes TCP through and writes a PROXY protocol header before the client's bytes. The [`proxy_protocol`](../configuration/transport/proxy_protocol.md) overlay reads it and makes the address it names the connection's source, which logs, routing (`source_ip`) and live connections then use. It sits directly after `tcp`.

```json [server.json]
{
  "version": 1,
  "log": { "level": "info", "outputs": [{ "type": "stderr" }] },
  "inbounds": [
    {
      "tag": "trojan-in",
      "listen": "0.0.0.0",
      "port": 8443,
      "network": "tcp",
      "transport": [
        { "type": "tcp" },
        {
          "type": "proxy_protocol",
          "settings": {
            "verification": { "trusted_proxy_addresses": ["10.0.0.2"] }
          }
        },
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
        "type": "trojan",
        "settings": {
          "users": [{ "name": "alice", "password": "change me" }]
        }
      },
      "fallback": { "server": "127.0.0.1", "server_port": 8080 }
    }
  ],
  "outbounds": [{ "tag": "direct", "protocol": { "type": "freedom" } }]
}
```

HAProxy, as TCP with the header:

```text
frontend https
    bind :443
    mode tcp
    default_backend apranik

backend apranik
    mode tcp
    server s1 10.0.0.5:8443 send-proxy-v2
```

- `trusted_proxy_addresses` is the balancer's address. Every connection must send the header, and one from any other peer is refused.
- Nothing checks that `proxy_protocol` comes right after `tcp`: put it there.
- For HTTP-level balancers and CDNs, use [`original_source_ip`](../configuration/transport/original_source_ip.md) on `ws` or `httpupgrade` instead.
