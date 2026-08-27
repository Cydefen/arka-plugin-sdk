# PostgreSQL reference plugin

This example demonstrates a multi-instance Arka application plugin. Each
instance identifies one PostgreSQL service and refers to credentials only by
opaque secret handles. It intentionally implements discovery and validation,
not `pg_dump` execution: production plugins must execute database tools only
inside the agent-provided capability sandbox and must stream their artifacts
through `OpenCapture`.

Run its contract test from the SDK root:

```sh
go test ./examples/postgresql/...
```

Two configurations of the same package are exercised concurrently by the SDK
conformance harness. Neither configuration nor secret handle is stored in
package-global state.
