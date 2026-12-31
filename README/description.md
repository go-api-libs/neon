---
tagline: Manage your Neon databases, in Go
---
A Go client for [Neon](https://neon.com), a service that runs Postgres databases for you. It creates and deletes projects, databases and users, copies a database into a branch to try something out, and gives the address to connect to.

In Neon, projects hold branches of a database, each with its own roles, databases and compute
endpoints. This library calls the [Neon API](https://neon.com/docs/reference/api-reference) from Go. It is generated
from Neon's own OpenAPI specification and checked against real calls.
