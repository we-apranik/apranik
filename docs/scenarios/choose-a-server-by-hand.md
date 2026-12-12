# Choose the server from a dashboard

A client whose server you pick yourself from a dashboard such as MetaCubeXD or yacd, through the [Clash API](../configuration/api/clash.md). Before you start, read [what these scenarios assume](index.md).

A [`selector`](../configuration/outbound/selector.md) group starts on its first member and changes only when you pick another. A switch closes the connections that went through the previous member.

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
    {
      "tag": "proxy",
      "protocol": {
        "type": "selector",
        "settings": { "members": ["server-a", "server-b"] }
      }
    }
  ],
  "routing": {
    "default_action": { "type": "route", "settings": { "outbound": "proxy" } }
  },
  "apis": [
    {
      "type": "clash",
      "settings": {
        "listen": "127.0.0.1",
        "port": 9090,
        "secret": "a long random string"
      }
    }
  ]
}
```

Switch without a dashboard:

```sh
curl -X PUT -H "Authorization: Bearer a long random string" \
  -d '{"name": "server-b"}' http://127.0.0.1:9090/proxies/proxy
```

- The choice is not saved: every start begins on the first member.
- If the chosen server fails, connections fail. Nothing switches for you; use [automatic failover](automatic-failover.md) for that.
- Closing connections on a switch needs live tracking, which is on whenever an `apis` entry exists.
