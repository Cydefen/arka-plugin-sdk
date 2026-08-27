# Arka application plugin SDK

This directory is the canonical source of the public
[`Cydefen/arka-plugin-sdk`](https://github.com/Cydefen/arka-plugin-sdk) repository.
It contains the versioned protocol, Go and Rust bindings, a conformance harness,
JSON schemas, and reference plugins for application-consistent backups.

An installed plugin package may be configured more than once. Every call is
scoped by `plugin_instance_id`; configuration and secret handles belong to that
instance and must never be cached globally by package name.

Start with [the English guide](docs/getting-started.md) or
[the Polish guide](docs/pl/getting-started.md). The trust and lifecycle design
is documented in [architecture.md](docs/architecture.md).

## Status

Protocol v1 is pre-release. Compatibility is checked by the Go conformance
harness and the suite golden fixtures. The public mirror is generated from this
subtree; changes are reviewed in `cydefen-suite` first.

## License

The SDK and protocol are licensed under Apache-2.0. Cydefen Arka itself remains
DEVTALENTS Sp. z o.o. proprietary software. Cydefen and Arka are brands of
DEVTALENTS Sp. z o.o.
