# Policy bundle design

Policy bundles let several routes reuse the same policy configuration. Bundle
names are local to a tenant namespace and references do not cross namespaces.

The compiler resolves a bundle's current revision whenever it builds a route
plan. This lets an operator roll out a policy adjustment without rewriting all
of its routes. The combined policies are sorted into safe execution phases:
authentication, rate limiting, request transforms, and auditing. Equivalent
adjacent steps are coalesced to keep emitted plans compact.

Bundle-derived steps include a `sourceBundle` field in serialized plans so
operators can trace an emitted policy back to its namespace-local definition.

Deleted bundles stop resolving immediately. A bundle with the same tenant and
name may be created again later as a new resource.
