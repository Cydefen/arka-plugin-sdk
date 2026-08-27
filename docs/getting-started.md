# Getting started

1. Implement `PluginService` using the generated Go or Rust bindings.
2. Keep all mutable state keyed by `plugin_instance_id`.
3. Describe a strict JSON configuration schema. Store credentials as named
   secret handles, never inline values.
4. Run the Go conformance harness against two configurations of the same
   package to catch accidental singleton state.
5. Build one deterministic binary per supported target and create a package
   manifest with SHA-256 digests and declared capabilities.
6. Submit the package for registry signing. Development mode can admit an
   explicitly pinned local digest but cannot be enabled by a remote policy.

The protocol is in `proto/cydefen/arka/plugin/v1/plugin.proto`. Generated code
is never edited directly; suite generation owns it.
