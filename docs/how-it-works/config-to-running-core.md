# From config file to running core

[![From config file to running components: the file or URL is loaded, config.Parse reads strict JSON and looks each type up in the registry, producing a blueprint that config.Check examines; every error and warning is collected with its location. With errors, nothing runs. Without, apranik check builds everything through builder.Verify without dialing, binding or logging. apranik run builds the log sinks, statistics, datasets, the resolver, the outbounds, the DNS servers, the router and each inbound (which binds its listener), starts group probes and the accept loops, and starts the APIs last. A reload, from SIGHUP or the API, checks the config source again, closes the running core and starts the new one, or starts the previous configuration again if the new one does not start.](../assets/diagrams/config-pipeline.excalidraw.svg)](../assets/diagrams/config-pipeline.excalidraw.svg)

- `config.Parse` reports what cannot be read: bad JSON, unknown module names,
  settings that do not decode, a module's own `Validate` failing.
- `config.Check` reports what can be read but cannot run: a missing field, a
  conflicting pair, an unsafe value. It opens nothing.
- `config.CheckDatasets` reads the [dataset](glossary.md#dataset) files the config names.
- `core/builder` turns the result into running components, loading certificates and
  binding listeners. A Go program can skip JSON and hand it a `blueprint.Blueprint`
  itself, as `cmd/apranik/cli/run.go` does.
