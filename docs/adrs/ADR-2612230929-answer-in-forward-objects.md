---
id: ADR-2612230929
status: proposed
date: 2026-12-23
---
# ADR-2612230929: forward-mcp answers in Forward's objects, not its endpoints

**Status:** Proposed
**Date:** 2026-12-23
**Context:** Hexagonal architecture (ADR-2610091315); tool quality standards (ADR-2610091555)
**Drivers:** One question asked on network 7209 took a long agent session to
answer: "which ATL-WEB-servers cannot reach their MySQL server on 3306?" The
Forward UI answers it from its search box. Most of the session went into joins
that the UI does for the user and forward-mcp leaves to the agent: what a name
is, which hosts a group holds, where a path is dropped, and what changed
between two snapshots.

## Context

Measured in that session (Skyforge, network 7209, snapshots 20376 to 20380):

| Fact | Value |
|---|---|
| Calls spent finding what `ATL-WEB-servers` was before the user pasted a UI search link | about 15 (device list, tags, `search_configs`, NQE config lines three levels deep, NQE endpoints, A10 pools) |
| Where it was | a HOSTS alias (Host Group), which forward-mcp had no tool to read |
| Path searches that came back PERMITTED and were wrong | 16, because `from=<leaf>` makes `src_ip` a header only, so the packet entered on the database's own port |
| Path searches that returned "No paths found" with no reason | 3 of 4 sources on first try |
| Intent checks that returned a violation count but no diagnosis | every FAIL (about 20) |
| Per-member checks run by hand to name the failing host | 4 per snapshot |
| Snapshots labelled Pre-Change / Post-Change, not shown until `list_snapshots` was called late | 5 |
| Largest NQE result (`network.cloudAccounts`) | 502,000 characters, over the client limit |
| NQE queries that failed on guessed syntax or fields | 4 (`[x \| x in ...]`, `network.hosts`, `f.lines`, a null `toLowerCase`) |
| Base URL accepted at startup with no scheme | `skyforge-fwd.dc.forwardnetworks.com`; failed on first call with `unsupported protocol scheme ""` |

What the same answer takes with the tools added on 2026-12-23
(`list_aliases`, `get_alias`, `run_intent_check`, `get_device_file`; 63 tools):

1. `list_snapshots`, `list_aliases`, `get_alias` for the web group and the
   `ATL_DB_SERVERS` / `app1_public_mysql` header aliases.
2. `run_intent_check` Isolation, once per web host, in the Post-Change and the
   Pre-Change snapshot.
3. `search_paths` for the one host whose verdict differs, in both snapshots.

About 15 calls. The decisions below bring it to about three.

The cause is one pattern. forward-mcp exposes endpoints (`/paths`, `/nqe`,
`/checks`); agents reason in objects (host, group, zone, snapshot, verdict).
Each missing join costs a guess, and a wrong guess often returns a confident
wrong answer rather than an error.

## Decision

Seven changes, ranked by the time they would have saved. Each one is a use
case behind existing or new `ports.ForwardAPI` methods, follows
ADR-2610091555, and ships with unit tests against the mock and adapter tests
against `httptest`.

### 1. `find`: resolve any name or address to its Forward object

A user's noun may be a device, an inferred host, an alias, a security zone, a
VRF, a location or a device tag. `find(query)` searches them all and returns,
per match: the kind, the identity, and how to use it in other tools, for
example `HOSTS alias, 4 members; use run_intent_check from_type=host_group`.

The UI's `/search` is not in the public API spec (25.6.4), so `find` composes
`GET /aliases`, NQE over `device.hosts`, `network.devices` and security zones,
and `GET /locations`. If a later API version publishes search, the adapter
switches to it behind the same port.

**Accepted when** `find("ATL-WEB-servers")`, `find("10.55.101.11")` and
`find("ATL-DB")` each return the right object in one call.

### 2. Hosts as first-class objects

`find_host(name | ip | mac | zone)` returns the attachment device and port,
VLAN, security zone, gateway interfaces and the aliases that contain the host,
which is what `get_alias` surfaced and NQE hid behind `device.hosts` and
null names.

### 3. Path search that cannot silently mislead

- Accept a host or a host group as the source, resolved to a
  `SubnetLocationFilter` on the host's attachment device, so `from` and
  `src_ip` never disagree.
- When `from` (a device) and `src_ip` are both given, say in the result that
  the packet may enter on any port of that device.
- When no path is found, say why: the source IP was not located, or no
  matching traffic exists.
- Lead every result with a verdict: forwarding and security outcome, the
  first device that drops, and the rule when known. Full hops follow.
- Test whether `include_network_functions` already returns the matched rule.
  Not tried in the session; if it does, the verdict line includes it.

**Accepted when** the 16 wrong PERMITTED results cannot be produced, and a
denied path's first line names the dropping firewall.

### 4. `compare_reachability(before, after, ...)`

One call that runs the same source, destination and headers in two snapshots
and returns, per source, delivered before and after, and which device's
verdict changed. Snapshot notes ("Pre-Change", "Post-Change") are shown by
`get_latest_snapshot` and `get_default_settings`, so a change question is
visible from the first call.

**Accepted when** the session's finding, that `atl-dc1-web-host11` lost
3306 to `10.0.33.183` between 20379 and 20380 with `atl-dc1in-panos-fw1`,
`sjc-dc1in-panos-fw1` and `us-west-2-pan_fw1` changing from PERMIT to DENY,
comes from one call.

### 5. Intent checks that name the failing members

`run_intent_check` gains `expand_members`: when a side is a host group, it
resolves the members with `GetAlias` and runs one temporary check per member,
returning a table of host, status and violations. A failing member is traced
with path search to name the dropping device, because the API returned no
diagnosis for any failed check in the session. Each check stays
non-persistent and is deleted, as today.

### 6. NQE written from the schema

- `describe_nqe_type(path)` returns the fields of a data model type, so a
  query is written from the schema, not by trial and error.
- `search_nqe_queries` ranks the library by intent; "list hosts with IP
  addresses" returned F5 STIG checks.
- A result over the client limit is not returned raw: the tool projects it to
  the top-level fields, or stores it and returns a summary, as large NQE
  results already do.

### 7. Fail fast on configuration; report the binding

- At startup, `FORWARD_API_BASE_URL` must have an `https://` scheme, and one
  authenticated call must succeed, or the server exits with the variable name
  and the fix.
- `get_default_settings` reports the bound instance URL and default network,
  which answers "is this server bound to X?" in one call.

## Consequences

- Most questions start with `find`, which costs more API calls than any one
  lookup: aliases, hosts and devices are read per call. Results are cached
  per snapshot.
- `compare_reachability` and `expand_members` multiply checks: members times
  snapshots. Both cap the member count and say when they truncate.
- Temporary checks become frequent. Deletion on a detached context, as in
  `run_intent_check`, is required, and a failed deletion is reported with the
  check ID.
- The tool count grows by five (`find`, `find_host`, `compare_reachability`,
  `describe_nqe_type`, plus the `expand_members` option); `TestRegisterServesEverything`
  and CLAUDE.md change with them.
- The forward-mcp-guide skill gains the object-first workflow: resolve names,
  check snapshot notes, then trace.

## Gate

The gate of ADR-2610091315, unchanged:

```bash
CGO_ENABLED=1 go build ./... && CGO_ENABLED=1 go vet ./internal/... ./cmd/... && CGO_ENABLED=1 go test -race -count=1 -skip TestIntegration ./internal/... && hexa analyze . --violations-only --exit-code
```

The grade stays A+. Each decision above is accepted when its "Accepted when"
example passes against network 7209, recorded as an integration test.
