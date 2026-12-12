# Blueprint

`core/blueprint` describes what to build, with nothing opened. `config` reads JSON into a `Blueprint`; the [builder](builder-and-startup.md) turns it into running components. Every module in it is already looked up in the [registry](modules-and-the-registry.md), decoded and validated, but no socket is bound and nothing dials. So a config can be checked on a machine that could never run it, and an embedder can write one in Go.

## How it works

The `Blueprint` holds `Version`, `Log`, `Inbounds`, `Outbounds`, `Datasets`, `DNS`, `Routing`, `Stats` and `APIs`.

- **Inbound:** tag, bind endpoint (required, no default: a forgotten field must not bind every interface), network, transport stack, one proxy (`Mixed` included), `Fallback`, `MuxCool` and the limits.
- **Outbound:** tag and exactly one of `Proxy`, `Freedom` or `Group`. Blocking is a routing action, not an outbound.
- **Transport stack:** `StreamTransportStack{Base, Overlays}` or the datagram form; the builder folds it.
- **Optional settings are pointers**, so "left out" (default) differs from "written zero" (refused by `config.Check`).

Validation happens twice. `config` refuses what a file can get wrong, reporting every problem with its location. `Verify` then builds without binding and finds what only building can: a certificate that does not load, a bad dataset, a DNS loop.

## Source

| Where | What |
| --- | --- |
| `core/blueprint` | `Blueprint`, `Inbound`, `Outbound`, routing, DNS, groups, central keys |
| `config` | JSON to blueprint, `Check`, `CheckDatasets` |
| `core/builder` | Blueprint to components |

## Rules and checklist

- Values only: opens nothing, holds no state.
- Exactly one of `Proxy`, `Freedom`, `Group` per outbound.
- A new central key is a typed field (pointer if optional), checked in `config`.
- The blueprint never names a module; it holds the value the registry made.
- Test: a config error names its location; `check` reports all problems together.
