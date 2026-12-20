---
description: "Write the config file from your app and check it before starting."
---

# Generate the config

Write the JSON file from your app's settings. The [configuration
reference](../../configuration/index.md) describes every key, and the
[scenarios](../../scenarios/index.md) are complete files to start from.

- Run `apranik check -config file.json` on every generated file before starting
  it. It builds everything without dialing, lists each problem with its location,
  and exits `1` if there is one. Show the problems to the user or your logs.
  `-ports` also finds a port that is already in use.
- Unknown keys are refused, so a misspelled key is an error, not a silent
  default. Set `min_core` so an older build asks for an upgrade.
- `apranik modules` lists what a build supports. Use it before offering a
  protocol.
- Keep `geosite.dat` and `geoip.dat` next to the config file; a relative
  [dataset](../../configuration/datasets.md) path is relative to it.
- Give the API and the local inbound a free port you choose, on `127.0.0.1`.
