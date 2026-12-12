# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.9.2] — 2026-12-12

### Security

- **Multipart upload gzip magic (#87):** `POST /v1/archives` rejects multipart file parts that do not start with `0x1f 0x8b` (same gate as raw bodies).
- **Go 1.27.4 → 1.27.5** in `go.mod` and the **Dockerfile** builder (`golang:1.27.5-alpine`, digest-pinned). Picks up the **2026-12-08** stdlib security fixes (**CVE-2026-97053**, **CVE-2026-97044**, **CVE-2026-97050**, **CVE-2026-97049**, **CVE-2026-97048**, **CVE-2026-97047**). README Go badge synced to **1.27.5**. Already published binaries do not pick this up until they are rebuilt.
- **`golang.org/x/net` floor `v0.65.0`:** `go.mod` replace + `make check-x-net-pin` (CI lint job).
- **Scanner gates:** `make security` and the Security workflow run pinned **gosec**, **staticcheck**, and **gitleaks** in addition to govulncheck, gocyclo, and Grype (image digest-pinned).
- **CI supply-chain:** pin GitHub Actions by SHA; Dependabot for gomod / github-actions / docker; patch coverage gate (≥80%) via `tools/coverpatch`.
- **Dependencies:** `golang.org/x/crypto` **v0.58.1 tip → v0.61.0**; AWS SDK v2 modules refreshed with the tidy after the `x/net` floor.

### Fixed

- **`RemoveUser` with share links (#88):** delete `share_links` for `created_by` in the same transaction so hard-delete is not blocked by FK 787; pins still cascade via FK.

### Documentation

- **SPEC / SECURITY (#89):** document share `use_count` lenient DB path, vps-s3 5s list cache TTL, multipart gzip gate, and user-delete share cleanup.

## [0.9.1] — 2026-11-21

### Changed

- **Split `internal/server` into core, httpapi, and web (#78):** shared state and domain helpers live in `internal/server/core`; JSON `/v1/*` handlers in `internal/server/httpapi`; HTML handlers in `internal/server/web`. `server.Server` embeds `*core.Core` and wires the mux. No route or behaviour change.

## [0.9.0] — 2026-11-21

### Security

- **Admin mutations fail-closed on audit insert** (`user.create`, `user.update`, `user.deactivate`, `apikey.revoke`): after a successful store write, a failed audit row yields **500** `audit unavailable` instead of silent success. File upload/download/delete remains fail-open. See SECURITY.md §Audit. (#55)

### Changed

- **Split `internal/server` templates and middleware (#31):** `internal/server/tmpl` (CSS, HTML templates, page/pager/filter URL helpers) and `internal/server/mw` (access log, security headers, RemoteIP). Handlers and auth wrappers stay in `server`. No route or behaviour change.
- **Retention `keep_last` is per cluster (#53):** `retain.Pick` groups by `ParseClusterSlug`; `max_age_days` stays global. List order uses stable newest-first ties (`rowid` / object id).
- **Pin-on-ingest:** `X-GFS-Pin: 1` or `?pin=1` on `POST /v1/archives` pins for the uploader after success (fail-open). HTML upload checkbox supported. SFTP / S3-list-only objects are not auto-pinned.
- **Drop synthetic `*_extra_test.go` names (#32):** fold store cases into the real `*_test.go` files; rename server coverage grab-bag to `handlers_edge_test.go`. Coverage gate unchanged (honest move, no padding).

### Documentation

- **Retention threat model:** SECURITY.md + SPEC §7 — per-cluster `keep_last`, global `max_age`, pin-on-ingest, ingest-flood gap (#54).

## [0.8.2] — 2026-11-20

### Security

- **Go 1.27.3 → 1.27.4** in `go.mod` and the **Dockerfile** builder (`golang:1.27.4-alpine`). Clears **GO-2026-6859** (`net/http`). README Go badge synced to **1.27.4**.

## [0.8.1] — 2026-11-08

### Security

- **MPTCP disabled on the gfs listener** (**CVE-2026-98432**). Same mitigation as groot-trigger: `net.ListenConfig.SetMultipathTCP(false)`, module `godebug multipathtcp=0`. A patched host kernel remains the real fix (plain IPv4 TCP still reaches the underlying race).
- Bump `golang.org/x/crypto` **v0.56.0 → v0.58.1-0.20261105095718-a1058eb15227** (tip; clears grype **GO-2026-5932**) and `modernc.org/sqlite` **v1.56.0 → v1.62.0** (and transitive `modernc.org/libc` / `memory`).
- Bump AWS SDK v2 direct deps: `aws-sdk-go-v2` **v1.47.8**, `config` **v1.33.16**, `credentials` **v1.20.16**, `feature/s3/manager` **v1.23.22**, `service/s3` **v1.114.9**, `smithy-go` **v1.28.8** (same Dependabot-style batch as groot).

## [0.8.0] — 2026-10-25

### Security

- **Go 1.26.6 → 1.27.3** in `go.mod` and the **Dockerfile** builder (`golang:1.27.3-alpine`). `crypto/x509` rejects chains that include compromised eMudhra intermediates (**CVE-2026-111943** / **GO-2026-6809**). Toolchain minor move, so the product cut is a minor. golangci-lint **v2.12.2 → v2.14.0** (v2.12.2 exits on `go 1.27` modules).
- Pin `goreleaser-action` to **v2.19.0** (was `version: ~2.16`).
- Bump `golang.org/x/crypto` to **v0.56.0** (**GO-2026-6354** / **GO-2026-6355**).

### Changed

- GFS-CONSENSUS: Azure Blob / `vps-azure` only after groot **#98** (`upload.azure`); not near-term.

## [0.7.0] — 2026-08-25

### Added

- Retention now treats `0` as "disable that limit": `GFS_KEEP_LAST=0`
  keeps everything by rank (no count cap), and `GFS_MAX_AGE_DAYS=0` keeps
  everything regardless of age. Positive values are safety-capped:
  `GFS_KEEP_LAST` clamps to a maximum of 10000, and `GFS_MAX_AGE_DAYS` clamps
  to a maximum of 768. `retain.Pick` treats a negative value as the legacy
  default (20 / 90). The 10000 / 768 ceilings are reasonable defaults rather
  than a hard product requirement; an operator who hits one should open an
  issue to make it configurable.

- The Captures/Activity pagers now support **First**/**Last** jump buttons, a
  numeric page window (current page highlighted, ellipsis across large gaps),
  and a **Go-to-page** input. With hundreds of pages you can now jump straight
  to a page or to either edge instead of clicking Next page by page
  ([#57](https://github.com/hrodrig/groot-share/issues/57)).

### Changed

- **Capture filename parsing is now positional.** `store.ParseClusterSlug`
  anchors on the terminal `-YYYYMMDD-HHMMSS` timestamp and treats everything
  after it as the cluster slug, so a cluster name can contain arbitrary
  characters (DO-style hosts, UUIDs, dots, dashes, even `develop`) without
  ambiguity. Old archives whose `--message` came *after* the timestamp follow
  the legacy content-based parse only where unambiguous. Pair with **groot
  `1.1.3`**, which writes the new `<…>-<timestamp>-<cluster>` order.

### Fixed

- Share link `max_uses` race (TOCTOU): concurrent downloads on a `max_uses=N`
  link could all pass the in-memory `Active()` check and oversell the cap.
  `IncrementShareUse` now performs an atomic conditional `UPDATE` (checks
  revoke / expiry / use-cap in the `WHERE`), and `GET /s/{token}` fails closed
  with `410 Gone` when the bump reports the link exhausted
  ([#38](https://github.com/hrodrig/groot-share/issues/38)).

- Deleting an archive no longer leaves orphaned `share_links` / `archive_pins`
  rows behind. `DeleteArchive` now drops dependents in the same transaction as
  the archive row, and the vps-s3 delete path (`removeBucket`) cleans them too
  via the new `Store.DeleteArchiveDependents`. Cleanup is explicit rather than
  foreign-key driven because a vps-s3 object key may be shared/pinned without a
  matching `archives` row
  ([#39](https://github.com/hrodrig/groot-share/issues/39)).

- Retention no longer deletes pinned or actively-shared archives.
  `SweepOnce` consults `Store.ProtectedArchiveIDs` (pins + non-revoked/expired/
  exhausted share links) and skips those objects, and fails closed (aborts the
  sweep) if the protected set cannot be read
  ([#45](https://github.com/hrodrig/groot-share/issues/45)).

- `ratelimit.Limiter` no longer grows its key map without bound. A paced
  inline janitor evicts keys whose events have all fallen out of the window
  (previously a one-request-per-unique-IP pattern left a permanent empty key)
  ([#43](https://github.com/hrodrig/groot-share/issues/43)).

- `POST /login` no longer mis-parses a form-encoded body when the client also
  sends `Accept: application/json`. The JSON/form branch now keys off the
  request `Content-Type` alone, so the body parse and the response shape can't
  disagree ([#50](https://github.com/hrodrig/groot-share/issues/50)).

- Expired sessions are now also purged opportunistically on each successful
  login, so the `sessions` table no longer grows monotonically between the
  hourly sweep ([#51](https://github.com/hrodrig/groot-share/issues/51)).

- Completeness badges are memoized per local archive for one minute, so the
  Captures page no longer re-opens and re-scans each `.tar.gz` manifest on
  every render ([#41](https://github.com/hrodrig/groot-share/issues/41)).

- The SQLite connection pool is raised from 1 to 4 connections so concurrent
  reads (auth lookups, listings) no longer queue behind a single connection.
  `busy_timeout` and `journal_mode=WAL` are now set in the DSN and applied to
  every pooled connection, keeping concurrent access safe
  ([#40](https://github.com/hrodrig/groot-share/issues/40)).

- All responses now carry defensive security headers — `nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, a
  `Permissions-Policy`, `Strict-Transport-Security` (TLS only), and a
  `Content-Security-Policy` (overridable via `GFS_CSP`, or disabled with
  `GFS_CSP=-`) ([#44](https://github.com/hrodrig/groot-share/issues/44)).

## [0.6.1] — 2026-08-22

### Security

- **Reflected XSS fixed (GHSA/go/reflected-xss):** the friendly 404 page
  (`notfound.go`) and the 410 share-gone page (`share.go`) rendered interpolated
  values with `text/template`, which does not context-escape HTML. A crafted
  request path could inject markup. Both templates now use `html/template`, so
  `{{.Path}}` and the like are escaped automatically. A regression test
  (`TestNotFoundEscapesUserPath`) locks the escaping behavior.

## [0.6.0] — 2026-08-22

### Added

- `GFS_BASE_URL` (optional): pins the base URL used in generated share-link
  download URLs. When set, `requestBaseURL` returns it verbatim (instead of
  deriving from `Request.Host` / `X-Forwarded-Proto`); it must be an absolute
  `http(s)` URL with a host or gfs refuses to start (fail-closed). The trusted
  reverse-proxy expectations are unchanged when it is left empty
  (`SECURITY.md` / `.env.example` updated).
- Friendly 404 (UI): unknown routes render a branded HTML 404 page through the
  standard `pageShell`; `/v1/*` API paths still return a JSON error.
- Share create form preset TTLs (`24 hours` / `7 days`) now show a selected
  state (`is-active`) and clear when a custom "until" datetime is typed.
- The one-shot "Copy" button on the share create result now confirms with
  "Copied!" feedback (with a clipboard fallback for non-secure contexts).

### Changed

- **Breaking — share routes moved off `/v1/archives/`:** the JSON API is now
  `GET/POST /v1/shares/{id...}` and `DELETE /v1/shares/{share_id}`, and the
  HTML UI is `GET/POST /shares/{id...}` + `POST /shares/{share_id}/revoke`.
  The `{id...}` wildcard sits at the end of the path so it can capture
  `vps-s3` S3 object keys containing `/` (Go 1.22+ `ServeMux` forbids a
  mid-path wildcard, which made the old nested layout 404 for such keys).
  Revoke is keyed by the share row id alone. SPEC §12 updated to match.
- `GET /s/{token}` now returns **410 Gone** (with a reason page — revoked /
  expired / exhausted) for a known share token whose link is no longer
  servable, instead of a plain 404. Unknown or malformed tokens still return
  **404** so token-guessing gets no oracle.
- Admin CSV/JSON activity export now downloads as a timestamped file
  `gfs-activity-YYYYMMDDHHMM.csv` / `.json` (UTC, minute precision) instead of
  a bare `activity.csv` / `activity.json`.

### Docs

- Operator documentation now warns that `GFS_TOPOLOGY` is a deploy-time
  choice: switching between `vps` and `vps-s3` after ingesting captures does
  **not** migrate archives between disk and bucket — pick the intended
  topology before ingesting.

## [0.5.1] — 2026-08-22

### Changed

- Home "Upload archive" CTA compacted from a tall stacked block to a single
  compact row (heading left, dropzone + action right), matching the height of
  the inventory summary strip and freeing the Captures grid
- Upload forms (dedicated `/upload` page and home inline) aligned to the
  canonical 24px inline gutter (was 20px), consistent with the card shell
- Activity filter row given the standard card gutter, aligning the
  action/actor/window selects with the "Recent events" heading

### Fixed

- Share action icon no longer duplicates the copy-link chain glyph; it now
  uses the Feather "share-2" (connected nodes) icon, visually distinct from
  "Copy download link"

### Docs

- `make help` now surfaces the existing `docker-build-amd64` target and notes
  it is the x86_64/VPS build path when running from Apple Silicon (where the
  native `docker-build` otherwise produces an `arm64` image)

## [0.5.0] — 2026-08-21

### Added

- Captures dashboard polish (Phase 10 / UX-01): inventory summary strip (count,
  bytes, distinct cluster slugs from the filename, in-transit count, storage
  topology) and a primary "Upload archive" CTA card above the table
- Per-user pin strip (Phase 10 / UX-01): `archive_pins` schema with cascading
  delete; `POST /v1/pin/archives/{id...}` and `DELETE /v1/pin/archives/{id...}`
  endpoints (also reachable via the unpin form-alias); the strip renders on
  Captures only when the user has at least one pin
- Filename cluster parser (`store.ParseClusterSlug`): best-effort extract of
  the cluster slug from a groot basename (`<prefix>-<short>[-since-<duration>]-<message?>-<YYYYMMDD>-<HHMMSS>-<cluster>.tar.gz`,
  the cluster being everything after the timestamp anchor). Conservative:
  returns `""` rather than guessing when the name does not look like a
  timestamped capture
- Captures facet bar (Phase 10 / UX-02): cluster chips with counts (always
  reflect the full inventory, not the post-filter one), search box
  (case-insensitive substring of the archive key), time-window chips
  (`24h` / `7d` / `30d` / all). Filter state lives in the URL as query
  params (`cluster`, `q`, `window`, `source`, `storage`); unknown values
  silently dropped. Empty state distinguishes "no captures yet" from
  "no matches" with a clear-filters link to `/`. Bar is hidden when the
  inventory is empty
- Inline dropzone upload (Phase 10 / UX-03): the "Upload archive" CTA card
  now embeds a dropzone with drag-and-drop, file name + size preview before
  send, `XMLHttpRequest` upload with a live progress bar and cancel button,
  and inline notices for success (`storage: transit` vs `local`), duplicate
  (`409`, showing the existing key), and too-large (`413`) — no page
  navigation. The XHR sends `Accept: application/json` to hit the JSON
  response branch instead of the browser-form redirect
- Responsive archive list (Phase 10 / UX-04): a card layout replaces the
  sortable table at ≤ 719px (key, source/storage pills, size, timestamp)
  with Download as a full-width primary button, copy-link preserved, and
  delete gated by role — no horizontal scroll on narrow screens
- Activity filters + admin export (Phase 10 / UX-05): the Activity page
  gains an actor substring / action / time-window filter bar (state in the
  URL as `actor`, `action`, `window`; unknown values dropped). Admins get
  CSV and JSON export buttons (`GET /v1/activity/export?format=csv|json`,
  admin-only, honors the same filters, streams the full log)
- Typed-name confirm (Phase 10 / UX-06): destructive actions (delete
  archive, remove user, revoke API key) now require typing the target
  name/key into a modal before the confirm button enables, replacing the
  plain browser `confirm()`. API keys remain shown once with a copy button
- Completeness badge (Phase 10 / UX-08): local (vps) captures show a
  `Complete` / `N of M jobs failed` / `Failed` badge read from the groot
  `extras/manifest.json` job counters via a capped 64 KiB gzip→tar member
  peek — fail-closed (non-groot or malformed archives are unmarked, never a
  full decompress). `s3`/`transit` rows stay unmarked
- Share-link admin UI (Phase 10 / UX-09): a server-rendered `GET
  /archives/{id}/shares` page lists active/expired/revoked links and offers a
  create form (preset `24h`/`7d` TTLs or custom `datetime-local`, optional
  label, optional `max_uses`) and per-link Revoke. A `Share` row action on
  Captures (admin-only) links to it. Created URLs are shown exactly once in
  the response body — never in a `Location` header, URL, or access-log path,
  and the page `GET` never re-emits the raw token. Revoke is a form alias
  redirect (`notice=revoked`); the Phase 9 JSON API is unchanged

## [0.4.0] — 2026-08-19

### Added

- External share links (Phase 9 / SHARE-01..03): admin-only time-limited download links for a single archive
  - `POST /v1/archives/{id}/shares` — create with `expires_at` **or** `expires_in` (mutually exclusive), optional `label` and `max_uses` (`1` = one-shot); full URL returned once
  - `GET /v1/archives/{id}/shares` — list active links (token never returned)
  - `DELETE /v1/archives/{id}/shares/{share_id}` — revoke before expiry
  - `GET /s/{token}` — unauthenticated streaming download proxied through gfs (works on `vps` and `vps-s3`); `404` on unknown/expired/revoked/exhausted
  - Token is 32 random bytes (hex); only its SHA-256 hash is stored; audit logs never contain the raw token

### Security

- Reject raw upload bodies that are not gzip by magic-byte check (B-6)
- Cookie `Secure` defaults to `true` (B-10)

### Changed

- Lower bcrypt work factor to `MinCost` in tests via `auth.UseTestCost()`; production stays `DefaultCost` ([#13](https://github.com/hrodrig/groot-share/issues/13))
- Cache vps-s3 object listings (5s TTL, invalidated on upload/delete/retry) to avoid a full `ListObjects` per page ([#12](https://github.com/hrodrig/groot-share/issues/12))
- PR/push CI runs govulncheck and directory Grype in the `security` job ([#20](https://github.com/hrodrig/groot-share/issues/20))
- Pin GoReleaser to `~2.16` instead of `latest` (I-2)
- Ingest internal errors return `500` (not `400`) (B-5)
- Background loops use signal-aware context instead of `context.Background()` (B-13)

### Fixed

- Delete removes the blob before the DB row; `GET .../delete` returns `404` instead of failing mid-way (B-14)

### Removed

- Dead `EqualHash` helper (B-9)

## [0.3.0] — 2026-08-19

### Added

- SFTP inbox watcher: `GFS_SFTP_INBOX` + `GFS_SFTP_POLL` (default 30s) ingest stable `*.tar.gz` with `source=sftp` (Phase 8 / ING-04)
- Captures Source pill **SFTP**; **vps-s3** object keys `{prefix}sftp/{yyyy}/{mm}/{dd}/{id}.tar.gz`

## [0.2.4] — 2026-08-19

### Security

- `vps-s3` HTTP ingest treats object-store `Head` errors as fatal when allocating a key ([#16](https://github.com/hrodrig/groot-share/issues/16))
- SQLite opens with `foreign_keys=ON`, WAL, `busy_timeout`; `gfs.db` is `chmod 0600` ([#18](https://github.com/hrodrig/groot-share/issues/18))

### Changed

- Retention sweep deletes expired session rows ([#19](https://github.com/hrodrig/groot-share/issues/19))
- Stuck-transit leftovers log at ERROR with `last_error` ([#21](https://github.com/hrodrig/groot-share/issues/21))
- PR/push CI runs the coverage gate; Security workflow runs govulncheck and directory Grype ([#20](https://github.com/hrodrig/groot-share/issues/20))
- BSD Make stub header names gfs ([#17](https://github.com/hrodrig/groot-share/issues/17))

## [0.2.3] — 2026-08-16

### Security

- Password change invalidates all sessions for that user; self-service also clears the cookie ([#9](https://github.com/hrodrig/groot-share/issues/9))

### Changed

- Document trusted reverse-proxy expectations for `Host` / `X-Forwarded-Proto` ([#8](https://github.com/hrodrig/groot-share/issues/8))
- Refresh `SECURITY.md` supported-versions wording ([#10](https://github.com/hrodrig/groot-share/issues/10))
- Strengthen `.env.example` bootstrap password placeholder and warning ([#11](https://github.com/hrodrig/groot-share/issues/11))

## [0.2.2] — 2026-08-16

### Security

- `vps-s3` download/delete reject object keys outside `GFS_S3_PREFIX` ([#5](https://github.com/hrodrig/groot-share/issues/5))
- Rate-limit `POST /login` per client IP and per username (default `GFS_LOGIN_RATE_LIMIT=20/1m` → `429`) ([#4](https://github.com/hrodrig/groot-share/issues/4))

### Changed

- Process logs emit pure slog JSON/text lines (no `gfs ` prefix) so jq and log shippers can parse stdout ([#6](https://github.com/hrodrig/groot-share/issues/6))

### Fixed

- Mark `github.com/aws/smithy-go` as a direct `go.mod` require (imported by `internal/blob`)

## [0.2.1] — 2026-08-13

### Fixed

- Build on Go 1.26.6 (stdlib CVEs reported against 1.26.5)
- Clamp `GFS_KEEP_LAST` / `GFS_MAX_AGE_DAYS` to `int` (CodeQL integer conversion)

### Added

- Operator chrome: `GFS_LOGIN_SIMPLE` (white `/login`, no product marks), `GFS_BRAND_SUB` (app-bar tag, default `archive door`), `GFS_FOOTER` (default family links; `-` hides)
- User **Name** (required). Header shows it, truncated at 30 runes (`Juan ...egro`). First admin defaults to `Administrator` or `GFS_BOOTSTRAP_ADMIN_NAME`. Login (`username`) is unique; only admin can change it (Users page / `PATCH /v1/users/{id}`). Own Settings: Name only.

### Changed

- Login gate uses the cropped crate + wordmark hero (~46 KiB JPEG) with a glass card; brand copy is not repeated above the form
- Users/Settings forms: field hints, specific password/username errors, and card padding so controls are not flush to the edge
- Admin Users: Activate and Remove on inactive accounts (JSON `DELETE` stays soft-deactivate)
- API keys record `last_used_at` on successful auth; Settings shows Last used (UTC) or `never`

## [0.2.0] — 2026-08-13

### Fixed

- Release CI: extra tests so merged coverage stays ≥80% on Linux runners (was 79.9% at the gate)

### Added

- RBAC: roles `viewer`, `uploader`, `admin` with permission checks on all authenticated routes
- API key scopes `upload` and `read`; list/revoke via `GET/DELETE /v1/me/api-keys`
- Admin HTML user management at `/admin/users`
- Self-service `/settings`: password change, API key create/revoke
- Copy download link button on Captures rows (absolute URL for CI artifacts)

### Changed

- Existing SQLite databases migrate `admin` boolean to `role` + `active`; legacy `admin=1` becomes role `admin`
- Minimum test coverage gate raised to 80% (`COVER_MIN`)
- Man page describes **gfs** (was incorrectly copied from groot-trigger)

## [0.1.x]

### Added

- Behavior contract: `docs/SPECIFICATIONS.md`
- Packaging scaffold mirrored from groot-trigger (Make, Docker, GoReleaser, CI)
- Stub `cmd/gfs` (`version` only; HTTP is Phase 2)

[Unreleased]: https://github.com/hrodrig/groot-share/compare/v0.9.2...HEAD
[0.9.2]: https://github.com/hrodrig/groot-share/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/hrodrig/groot-share/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/hrodrig/groot-share/compare/v0.8.2...v0.9.0
[0.8.2]: https://github.com/hrodrig/groot-share/compare/v0.8.1...v0.8.2
[0.8.1]: https://github.com/hrodrig/groot-share/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/hrodrig/groot-share/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/hrodrig/groot-share/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/hrodrig/groot-share/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/hrodrig/groot-share/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/hrodrig/groot-share/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/hrodrig/groot-share/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/hrodrig/groot-share/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/hrodrig/groot-share/compare/v0.2.4...v0.3.0
[0.2.4]: https://github.com/hrodrig/groot-share/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/hrodrig/groot-share/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/hrodrig/groot-share/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/hrodrig/groot-share/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/hrodrig/groot-share/compare/194bd24...v0.2.0
