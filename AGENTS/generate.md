# When upstream outgrows cmd/generate

`cmd/generate` builds the library from Neon's own specification,
`api/openapi-v2_original.json`, which `go generate` fetches afresh outside a
Claude Code session or CI, together with Neon's API reference, `api/api.md`.

Upstream writes OpenAPI 3.0; the openapi library reads 3.1. `upgrade.go`
turns the one into the other by rules, before the library reads it:
`nullable` becomes a `"null"` type, a nullable `allOf` of one reference, its
type repeated beside it, becomes an `anyOf` of the reference and null, boolean `exclusiveMinimum` and
`exclusiveMaximum` become the bounds themselves, and a pattern Go's regexp
package cannot compile, the format `int` and `minProperties` are dropped.
`bearerOnly` keeps the `BearerAuth` scheme alone, the API keys Neon's
documentation describes, and names the variable the client reads it from
`NEON_API_KEY`; it fails if upstream renames the scheme.

One table holds what no rule can know. When upstream changes in a way it no
longer fits, `go generate` fails and names it:

- `parameterDescriptions` in `parameters.go`: what a parameter upstream leaves
  undescribed is, by its name, worded as upstream words the parameter of that
  name elsewhere, or as the operation's own description explains it. The
  generated specification must pass `ValidateStrict`, which wants every
  parameter described. An entry no parameter needs fails the run too.

After the upgrade, the openapi-enrich, openapi-flatten and openapi-compress
passes run as libraries with the recordings in `api/interactions.json`, then
openapi-codegen writes `pkg/neon`. `TestRun` runs all of it offline and finds
the result as committed.

`pkg/neon/errors.go` is hand-written: it gives each error body the API sends an
`Error` method. A new error schema upstream fails the build until it has one.
