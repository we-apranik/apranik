---
description: "Read and control a running Apranik through the Clash API."
---

# Control it

The Clash API follows Mihomo's shapes, so a Clash dashboard can show it. Put it on a
loopback address with a long `secret`, and send `Authorization: Bearer <secret>`
with every request. [Every endpoint](../../configuration/api/clash-endpoints.md) is
listed; the ones an app uses most:

| To | Call |
| --- | --- |
| Show speed and totals | `GET /traffic` |
| List live connections | `GET /connections` |
| Close connections | `DELETE /connections`, `DELETE /connections/{id}` |
| Switch servers | `PUT /proxies/{name}` on a [selector](../../configuration/outbound/selector.md) |
| Test servers | `GET /proxies/{name}/delay`, `GET /group/{name}/delay` |
| Add or remove users | `POST` and `DELETE /inbounds/{tag}/users` |
| Reload the config | `POST /reload` |
