# Modules and the registry

Every module kind embeds `Config` (`Validate() error`, `Warnings() []string`) and
has `Info() ModuleInfo`. The module value *is* its configuration: core decodes the
config file's `settings` straight into it, so `spec` never names a config field.

A module is a package under `module/` that exports a constructor whose return
type is the kind it fills (a [proxy protocol](glossary.md#proxy-protocol) that fills several returns their
combination, and is registered once):

```go
func NewBaseStreamTransportModule() spec.BaseStreamTransportModule       // module/transport/base/tcp
func NewOverlayStreamTransportModule() spec.OverlayStreamTransportModule // module/transport/overlay/tls
func NewProxyModule() spec.StreamProxyModule                             // module/proxy/socks5
func NewProxyModule() spec.StreamAndDatagramOverStreamProxyModule        // module/proxy/trojan, vless
func NewSnifferModule() spec.SnifferModule                               // module/sniffer/tls
```

The module value is the settings; its `New...` methods build the running parts
once, per role (a TLS server loads its certificates there).

`core/registry` stores these constructors by name, and for a proxy protocol one entry per name that shows the one built value under each kind it fills. `registry.Default()`
in `core/registry/default.go` is the only place in the project that names a
module. There is no `init()` and no global registry, so a Go program using Apranik can build a
registry containing modules Apranik has never heard of.

[![How modules are registered and looked up: core/registry/default.go is the only file naming modules and registers every transport, proxy protocol, sniffer, DNS server and API into typed tables. Trojan and VLESS are each registered once, as a module that fills the stream and datagram-over-stream kinds. Every registration is checked; config.Parse looks modules up by name and position.](../assets/diagrams/module-registry.excalidraw.svg)](../assets/diagrams/module-registry.excalidraw.svg)
