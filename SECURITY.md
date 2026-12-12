# Security policy — gfs

## Scope

Web/API door for groot `.tar.gz` archives on a VPS (optional S3-compatible backend).
Treat user passwords, api_keys, and bucket credentials as sensitive. Never log them
(see `docs/SPECIFICATIONS.md`).

On topology `vps-s3`, download and delete are scoped to `GFS_S3_PREFIX` so gfs cannot
read or remove arbitrary objects elsewhere in a shared bucket.

`POST /login` is rate-limited in-process (default `GFS_LOGIN_RATE_LIMIT=20/1m` per
client IP and per username).

Password changes invalidate all sessions for that user (Settings, `PATCH /v1/me`, or
admin password patch).

## Multipath TCP (CVE-2026-98432)

Go 1.24+ enables Multipath TCP on Linux listeners by default
(`GODEBUG multipathtcp=2`). **CVE-2026-98432** is a use-after-free in the Linux
kernel IPv4 TCP options path (CVSS 9.8) with a public remote-root exploit against
hosts exposing an MPTCP listener. gfs mitigates the published path:

| Layer | Mitigation |
| ----- | ---------- |
| Binary | The gfs listener calls `net.ListenConfig.SetMultipathTCP(false)`, so it never opens an MPTCP socket. This overrides both the system default and `GODEBUG`. |
| Module default | `go.mod` sets `godebug multipathtcp=0` for every binary in the module. |

**Kernel patching is still required.** Plain IPv4 TCP can still reach the
underlying race. Patch the host kernel to a fixed release. Setting
`GODEBUG=multipathtcp=1` in the environment does **not** re-enable MPTCP for
gfs: the explicit `SetMultipathTCP(false)` wins.

## Deployment (TLS / proxy)

gfs does not terminate TLS itself. Put a **trusted** reverse proxy in front (see
[groot-share-selfhosted](https://github.com/hrodrig/groot-share-selfhosted)).

Absolute links (copy-download URL) use `Request.Host` and, when not serving TLS
directly, `X-Forwarded-Proto`. The proxy must overwrite those headers; do **not**
expose gfs to untrusted clients that can set `Host` / `X-Forwarded-*`.

To make the external URL fully deterministic and avoid relying on
proxy-overwritten headers, set `GFS_BASE_URL` (e.g.
`https://share.example.com`). When set, gfs uses it verbatim for every share
link it returns and ignores `X-Forwarded-Proto` / `Host` from the request.
This is the fail-closed path; the env-var value must be an absolute
`http(s)://` URL with a host, or gfs refuses to start.

## Client IP (audit / access log)

gfs records the value of `r.RemoteAddr` only — it does **not** read
`X-Forwarded-For` or any other proxy header. On the standard deployment the
reverse proxy terminates the client connection, so the IP written to the audit
log and the access log is the **proxy's** IP, not the end client's. If you need
the true client IP, configure your proxy to pass it and gate on that being a
trusted hop; gfs itself performs no such parsing today. (There is no way to
make `RemoteAddr` a client IP without either terminating TLS at gfs or teaching
gfs to trust a proxy hop.)

## Retention threat model

Retention deletes home objects that fail **either** `keep_last` (newest-first
rank **per cluster slug**) **or** `max_age_days` (global). See SPEC §7.

### Ingest flood vs `keep_last` (#54)

An attacker who can **write into the same home prefix** (compromised cluster
credentials, shared bucket write, or any ingest path that lands objects under
`GFS_S3_PREFIX` / local data dir — **not** requiring a gfs admin session) can
upload many newer fake captures **for that cluster**. Legitimate archives then
fall past that cluster’s `keep_last` window and are deleted on the next sweep,
audited as `actor=retention`. This is a by-design limit of rank-based
retention, not a gfs auth bypass.

**Pins and active share links (#45)** protect pinned/shared objects. HTTP
pin-on-ingest (`X-GFS-Pin` / `pin=1`) covers on-demand evidence uploaded
through gfs. Objects that only appear via cluster `upload.s3` (never POST to
gfs) still need a manual pin in the UI unless the producer switches to HTTP
ingest with the header.

**Not implemented (future):** quarantine of suspicious burst ingest, pause of
retention during a flood, or WORM/immutability semantics. Operators today
should raise `GFS_KEEP_LAST` / `GFS_MAX_AGE_DAYS`, pin critical captures, and
treat write access to the home store as equivalent to the ability to displace
unpinned evidence within a cluster.

### Per-cluster `keep_last` (#53)

`retain.Pick` applies `keep_last` **per** `ParseClusterSlug` bucket (empty
slug for unparseable keys). `max_age_days` is still global. Mixed clusters in
one prefix no longer share a single top-N window.

## Audit

### File operations (fail-open)

`InsertAudit` failures for archive upload / download / delete (and similar file
paths) are logged at error level and then ignored — those primary operations
still proceed. This is a deliberate **fail-open** trade-off: an audit-log
outage must not take down the evidence door it is meant to watch.

### Admin mutations (fail-closed)

Privileged identity mutations require a successful audit insert after the
store write succeeds. Covered actions: `user.create`, `user.update`,
`user.deactivate`, `apikey.revoke`. If the audit insert fails, the handler
responds **500** with `audit unavailable` (JSON or plain text for HTML
settings revoke). Residual: the store mutation may already have applied when
the audit insert fails; wrapping both in one SQLite transaction is a future
hardening step.

### Share download use_count (lenient on DB hiccup)

Public `GET /s/{token}` fail-closes on exhausted, revoked, expired, or unknown
links. If the atomic `use_count` bump fails for another database error after
the link already passed the active check, gfs logs a warning and **still
streams** the archive. Prefer not breaking a legitimate download when SQLite
is momentarily unavailable; the counter may under-count that one request.

### vps-s3 list cache

On topology `vps-s3`, Captures and `GET /v1/archives` memoize the bucket listing
for **5 seconds**. Ingest/delete/retry through gfs invalidate the cache.
Objects appearing or disappearing only via direct S3 API access may take up to
that TTL to show in gfs.

## Tooling gates

`make security` and the GitHub Actions **Security** workflow run **govulncheck**,
**gocyclo**, **Grype**, **gosec**, **staticcheck**, and **gitleaks**. Failures
block `make release-check`. Dependabot watches Go modules, GitHub Actions, and
Docker bases. Container bases and the Grype image are pinned by digest. CI also
enforces the `golang.org/x/net` floor (`make check-x-net-pin`) and a patch
coverage gate (≥80% on changed coverable Go lines).

## Supported versions

| Version | Supported |
| ------- | --------- |
| Latest release | Yes |
| Older releases | No — upgrade |

## Reporting a vulnerability

**Do not open a public issue** for undisclosed vulnerabilities.

- Preferred: GitHub Security Advisories on this repository.
- Alternatively: contact the maintainer via [github.com/hrodrig](https://github.com/hrodrig).
