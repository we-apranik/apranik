# Serve several users and manage them live

A VLESS server with named users, per-user rules and traffic counts, managed while it runs through the [Clash API](../configuration/api/clash.md). Before you start, read [what these scenarios assume](index.md).

Each user has a `name`, which routing, statistics and logs use. A rule can match on it. Here `guest` may not use UDP, while `alice` can. Users added through the API apply from the next handshake and are not saved: a restart reads the file.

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
            { "name": "alice", "uuid": "b831381d-6324-4d53-ad4f-8cda48b30811" },
            { "name": "guest", "uuid": "5783a3e7-e373-51cd-8642-c83782b807c5" }
          ]
        }
      },
      "fallback": { "server": "127.0.0.1", "server_port": 8080 },
      "max_tcp_connections": 5000
    }
  ],
  "outbounds": [{ "tag": "direct", "protocol": { "type": "freedom" } }],
  "routing": {
    "rules": [
      {
        "match": { "user": ["guest"], "network": "udp" },
        "action": { "type": "block" }
      }
    ],
    "default_action": { "type": "route", "settings": { "outbound": "direct" } }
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

Over an SSH tunnel to port 9090:

```sh
curl -H "Authorization: Bearer a long random string" \
  http://127.0.0.1:9090/inbounds/vless-in/users

curl -X POST -H "Authorization: Bearer a long random string" \
  -d '{"name": "bob", "uuid": "0b4b5ae8-3a67-4f4a-9a8b-3b1f0c2c8e11"}' \
  http://127.0.0.1:9090/inbounds/vless-in/users

curl -X DELETE -H "Authorization: Bearer a long random string" \
  http://127.0.0.1:9090/inbounds/vless-in/users/guest
```

- Removing a user ends their connections on that inbound.
- Every authenticated user is counted by name, with no setting for it; read them through the API.
- Keep the API on loopback. It can add and remove users.

See [Users](../configuration/inbound/users.md) and [Stats](../configuration/stats/index.md).
