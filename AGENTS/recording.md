# Recording

`make record` runs `TestRecord` in `pkg/neon/record_test.go`, against the real
API, with the key in `NEON_API_KEY`. In a Claude Code session the network proxy
adds the key, so any value will do: `NEON_API_KEY=proxy-injected make record`.
A free plan is enough.

It reads the account and its first organization, the active regions, the API
keys and the projects. Then it makes a sandbox project, `go-api-libs-record`,
in that organization, and works only there:

- renames the project and counts its branches;
- makes a branch with a read-write compute endpoint, then lists, reads and
  renames it;
- makes a role, reads it, resets its password and reveals it;
- makes a database the role owns, then lists, reads and hands it back to the
  project's owner;
- lists, reads and suspends the endpoint, and asks for a pooled connection
  string;
- lists the operations and reads one;
- deletes the database, the role and the branch.

The project itself is deleted in the test's cleanup, so it goes even where the
test fails. Between changes, the test waits for the project's operations to
end, polling `ListProjectOperations`. It also asks for an unknown project, so
that the 404 Neon answers is recorded.

`maskAccount` masks the recordings before they replace
`api/interactions.json`:

- every value the answers about the account give (the user, the
  organizations and the API keys) under `id`, `name`, `last_name`, `email`,
  `login`, `image` or `handle`, wherever it occurs, as the organization's ID
  in a path or a body;
- the members `email`, `login`, `image`, `last_name`, `last_used_from_addr`
  (the IP a key was last used from), `connection_uri` and `uri` (connection
  strings, which carry a password).

cassette masks `password` and the `Authorization` header itself. The
sandbox's IDs, gone with it, are left as they are.
