# Switch between servers automatically

A client with two servers that uses the fastest one and moves when it stops working. Before you start, read [what these scenarios assume](index.md).

A [`urltest`](../configuration/outbound/urltest.md) group sends one timed HTTP request through each member every interval and prefers the fastest. The routing default sends everything through the group, and `direct` is a last resort in a [`fallback`](../configuration/outbound/fallback.md) group, so the apps keep working if both servers are down.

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
      "tag": "server-a",
      "server": "a.example.com",
      "server_port": 443,
      "transport": [{ "type": "tcp" }, { "type": "tls" }],
      "protocol": { "type": "trojan", "settings": { "password": "change me" } }
    },
    {
      "tag": "server-b",
      "server": "b.example.com",
      "server_port": 443,
      "transport": [{ "type": "tcp" }, { "type": "tls" }],
      "protocol": { "type": "trojan", "settings": { "password": "change me too" } }
    },
    { "tag": "direct", "protocol": { "type": "freedom" } },
    {
      "tag": "auto",
      "protocol": {
        "type": "urltest",
        "settings": {
          "members": ["server-a", "server-b"],
          "probe": { "interval": "2m", "timeout": "8s" },
          "tolerance": "100ms"
        }
      }
    },
    {
      "tag": "failover",
      "protocol": {
        "type": "fallback",
        "settings": {
          "members": ["auto", "direct"],
          "probe": { "interval": "1m" }
        }
      }
    }
  ],
  "routing": {
    "default_action": { "type": "route", "settings": { "outbound": "failover" } }
  }
}
```

- `tolerance` stops the group swapping between servers that measure about the same.
- A member whose probe failed is tried last, not never.
- A group only has `tag` and `protocol`. A member may be another group.
- Sending traffic direct when both servers fail may reveal what you reach. Drop `direct` from `failover` if that matters more than staying online.
- Probes start with `run`, never with `check`.

See [Outbound groups](../configuration/outbound/groups.md) and [Probe](../configuration/shared/probe.md).
