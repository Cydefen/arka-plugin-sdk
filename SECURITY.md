# Security

Do not open a public issue for a suspected vulnerability. Report it through
the private security advisory flow in the public GitHub repository.

Plugins are untrusted child processes. The Arka agent grants only the declared
capabilities, resolves opaque secret handles immediately before a call, applies
deadlines, and revokes the process after the job. A plugin must never log
configuration JSON, secret values, capture content, or bearer capabilities.
