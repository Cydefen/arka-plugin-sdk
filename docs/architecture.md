# Plugin architecture

## Boundary

The privileged endpoint agent owns plugin admission and lifecycle. A plugin is
a separately signed process; it is not loaded into the agent address space. It
speaks `cydefen.arka.plugin.v1.PluginService` over a private local transport.
The package signature and digest are verified before execution, then the
handshake binds the process to the admitted package digest and a fresh nonce.

```text
Admin policy -> signed registry entry -> endpoint agent admission
                                           |
                                           +-> plugin instance A configuration
                                           +-> plugin instance B configuration
                                           |
                                           +-> short-lived plugin process
                                                 -> capture artifacts/sources
                                                 -> Kopia snapshot worker
```

## Multi-instance rule

`plugin package` and `plugin instance` are different identities. One PostgreSQL
package can back up dozens of clusters. Each instance has an immutable ID,
revisioned JSON configuration, independent opaque secret handles, health,
schedule bindings, and rollout state. Calls missing or mixing instance IDs are
rejected. A package update does not rewrite instance configuration; explicit,
dry-runnable `MigrateConfig` does.

## Lifecycle

1. `Handshake`, `Describe`, signature/digest and protocol negotiation.
2. `ValidateConfig`, `TestConnection`, and optional `Discover` per instance.
3. `PrepareCapture`; then optional `Quiesce`.
4. `OpenCapture` streams opaque artifacts and filesystem source handles.
5. The agent passes approved sources to the Kopia worker.
6. `FinalizeCapture` always runs, including failure and cancellation paths.
7. `PlanRestore` exposes destructive steps for approval; `Restore` can execute
   only the approved step IDs.
8. Deadlines or `Cancel` terminate work; the agent then revokes the process.

## Trust and isolation

- The vendor-signed registry binds publisher, package, version, digest,
  protocol range, platforms and requested capabilities.
- Admin may mirror signed bytes but cannot mint vendor trust.
- Secrets are references in persisted configuration and values only in memory.
- Capabilities default to deny. Filesystem, network, process, database, secret,
  and OS-snapshot access are admitted separately.
- stdout/stderr are treated as untrusted diagnostic streams and scrubbed and
  bounded by the agent. Backup data never goes to Platform telemetry.
- Conformance is necessary but not sufficient for registry admission; packages
  also require static analysis, signing, provenance and platform sandbox tests.
