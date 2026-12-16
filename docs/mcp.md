# MCP server (read-only)

gonzbd can answer the [Model Context Protocol](https://modelcontextprotocol.io/) so that an AI
assistant can read the queue, the history, one job and why a job waits, runs at its speed or
failed. It is **read-only**: no tool changes anything, and every answer is scrubbed of secrets.

It is off by default. Turn it on in **Settings, API access, MCP server**; the same page shows
the address and ready-made client configurations. While it is off, `/mcp` answers `404`.

## Connecting

The endpoint is `POST /mcp` (under the base URL, if you set one). It takes a **Bearer
credential only**, in the `Authorization` header: never in the query string, never `X-Api-Key`,
never a session cookie.

| Credential                                         | Accepted                             |
| -------------------------------------------------- | ------------------------------------ |
| Per-app key with the `mcp` scope                   | yes; it reaches MCP and nothing else |
| Per-app key with `read_only`, `full`; the main key | yes (they can read anyway)           |
| Personal API token (any scope)                     | yes; the tools only read             |
| `add_only`, `own_jobs_only`, `metrics`, NZB key    | no, `403`                            |
| A plugin's key                                     | no, `401`                            |

Make a key in **API keys per app** with the scope "MCP (read only)". An `mcp` key is refused by
the native API and the SABnzbd API. Each credential is rate limited like the rest of the API
(`429` with `Retry-After`), a request body is limited to 64 KiB, an answer to 256 KiB, and at
most 8 requests run at once.

A request with an `Origin` header is refused (`403`) unless the origin is this host or one of the
trusted origins (`trusted_origins` in the configuration, or `GONZBD_TRUSTED_ORIGINS`): that is the DNS-rebinding check the
transport requires. Clients that are not browsers send no `Origin` and pass.

Generic client entry:

```json
{
  "url": "https://gonzbd.example.com/mcp",
  "headers": { "Authorization": "Bearer YOUR_KEY_OR_TOKEN" }
}
```

Claude Code (`.mcp.json`; a `url` entry needs `"type": "http"`):

```json
{
  "mcpServers": {
    "gonzbd": {
      "type": "http",
      "url": "https://gonzbd.example.com/mcp",
      "headers": { "Authorization": "Bearer YOUR_KEY_OR_TOKEN" }
    }
  }
}
```

or `claude mcp add --transport http gonzbd https://gonzbd.example.com/mcp --header "Authorization: Bearer YOUR_KEY_OR_TOKEN"`.

Claude Desktop's `claude_desktop_config.json` describes local programs (`command` and `args`) in
the MCP documentation and has no field for a header; connect it through a program that bridges
stdio to this address, or use a client that supports remote servers with headers.

## Tools

Every tool carries `readOnlyHint: true` (and `destructiveHint: false`).

| Tool                | What it reads                                                                                                                                                                                                                          |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `get_server_status` | paused state, bandwidth limit, speed, jobs queued and running, free disk space                                                                                                                                                         |
| `list_queue`        | the queue; filters `state`, `q`, `category`, `sort`; paging `limit` (1 to 100), `offset`                                                                                                                                               |
| `list_history`      | finished jobs; filters `outcome`, `code`, `q`, `category`, `from`, `to`, `sort`, `archived`; paging                                                                                                                                    |
| `get_job`           | one job by id: state, transitions, folders, source host, progress, and the playable media files (`stream_files`: `name`, `size`, `ready_bytes`, `state`, `content_type`, `kind`, `playable`, `source`; never a link); never a password |
| `explain_job`       | why a job waits, runs at its speed or failed: the queue explanation, the failure reason code (see [troubleshooting](troubleshooting.md)) with its parameters and text, the last transitions                                            |

A personal token of a user with the **user** role shows that user's own jobs only, as in the rest of the API.

The tools read the same data as the native API (`/api/v1/queue`, `/history`, `/jobs/{id}`,
`/jobs/{id}/explain`, `/status`, `/storage`), through the server's own handlers. A tool can issue
`GET`s on those paths and nothing else.

## Secrets

Every output goes through the redaction layer before it is sent: URL credentials and secret query
parameters, `key=value` secrets and bearer tokens in text, fields named like a secret, and every
literal secret stored in the database (server passwords, API keys, NZB passwords, indexer keys,
plugin and integration secrets, webhook signing secrets, two-factor secrets and settings that
hold a secret). The list is read from the schema on each call, so a new column named
`password` or `secret` is covered. If the list cannot be built, the answer is withheld. This is
pattern matching, not a guarantee: do not put a secret in a job name on purpose.

## Protocol

The endpoint speaks Streamable HTTP, replying with a single JSON object (no stream; `GET` answers
`405`, as no session is issued). It serves the current revision (2026-07-28: no handshake,
version and identity in `_meta`, `server/discover`, the `MCP-Protocol-Version`, `Mcp-Method` and
`Mcp-Name` headers) and the earlier ones (2025-11-25, 2025-06-18, 2025-03-26: `initialize`
negotiates a version), chosen per request. An unknown version gets `400` and the supported list.
