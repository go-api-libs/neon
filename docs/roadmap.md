# Roadmap

## Recordings

`TestRecord` (see [AGENTS/recording.md](../AGENTS/recording.md)) records
projects, branches, roles, databases, endpoints and operations, the account
and its organizations, regions and API keys. The rest of the API is generated
from Neon's specification alone: snapshots, Neon Auth, the Data API, buckets,
functions, organizations' members and keys, VPC endpoints and consumption. A
call of those added to `TestRecord` checks the specification against the API.

Once the owner is content with the recordings, `record_test.go`,
`AGENTS/recording.md` and this entry are deleted.
