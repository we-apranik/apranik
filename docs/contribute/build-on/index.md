---
description: "How a client app or server panel runs Apranik: build the binary, write its config, run it and control it."
---

# Build on Apranik

For developers of a client app or a server panel. Apranik is the engine: your app
provides the interface and the config file, runs the `apranik` binary and, if it
wants, controls it through an API. You need no change to Apranik itself.

::: info Pre-release
There is no release yet. The command line, the config file format and the Clash API
can still change, so build a specific commit and test an upgrade before shipping it.
:::

## Build and ship

Build the binary for each platform you ship: `go build -o apranik ./cmd/apranik`,
with `GOOS` and `GOARCH` set. [Install and run](../../get-started/install.md) lists which platforms
build and which are tested. Pin the commit; `apranik version` prints it.

## The steps

1. [Generate the config](configure.md): write the JSON file and check it.
2. [Run it](run.md): start, reload, stop and read the logs.
3. [Control it](control.md): the Clash API.
4. [Upgrade](upgrade.md): keep your app and the binary in step.

## Other ways in

The Go packages can be used as a library, but the binary and its config file are
the main interface. To add a protocol or transport to Apranik instead, see
[Build with Apranik](../build-with/index.md).
