# Development evidence and acceptance gates

## M3–M5 local integration

The following rows record exercises, not milestone sign-off. The PRs are stacked; reproduce on the top branch using disposable data. `make bootstrap`, `make dev`, then `make check`, `make smoke` and `make e2e` from a second shell. Smoke tests modify accounts, visibility, queues, publications and audit history. Chromium uses separate listener, second listener, Studio and read-only Studio sessions. Never run against shared data.

| Area | Changes and evidence | Still required |
|---|---|---|
| F01 | #54, #58: enrollment, credentials, avatar, user state and revoked sessions; opt-in integration test and HTTP checks | Review registration abuse controls, old hashes and role permissions |
| F02 | #64, #72: placement windows, artist shelves, editorial and shared playlists, category filters; smoke checks future and withdrawn slots | Product review for curated content, larger catalogs and preview fidelity |
| F03 | #56, #62, #74: scoped search, credits, MV withdrawal, reassignment, reversible song retirement; API and browser tests | Legacy ID redirects, unused credit retirement and full media replacement parity |
| F04 | #48, #50, #56, #74: playback, lyrics, queue, downloads and exclusive video; simulated clock advance, version conflict and partial queue tests | Device and real expiry testing, download policy and full decoding review |
| F05 | #50, #72: ordered private and editorial lists, version conflicts and favorites | Confirm album favorites, catalog limits and independent cover editing |
| F06 | #50, #66: three charts, personal artist and track rankings, event deduplication and daily archives. Mixed-day replay uses connection-local MySQL fixtures | Verify legacy counters and UTC boundary; song credit at 30 seconds or half duration, whichever comes first. Explicit collection starts and MV playback are separate, not royalty metrics |
| F07 | #52, #64, #68: opt-in profiles, follows, list visibility, replies, likes and moderation; cross-account withdrawal checks | Independent privacy review and large-directory pagination |
| F08 | #52, #60, #75: live delivery, image revocation, single-side removal, forced socket loss and nonzero cursor recovery on the same page | Sustained outage, multi-device and load testing; image retention and cleanup |
| F09 | #52, #68, #74, #75: settings, feedback and response filters; language and theme changes with a restored queue | Translation and accessibility review across all screens |
| F10 | #54, #64, #66, #74, #75: role enforcement, bulk rollback, retries, read-only reports and audit, 360 and 768 px checks | Incident and maintenance UX, release rehearsal, load and recovery evidence |

[Offline staging](offline-rehearsal.md) (#70) covers a synthetic 101-row snapshot only. No live source or destination is connected. An authorized export, real schema mapping, full restore rehearsal and independent review are blocking gates. Automated checks, viewport checks and self-review are not visual sign-off, independent approval or authorization to merge.

### Build-only rehearsal (#77)

Run `bash deploy/rehearse.sh` from a reviewed commit after full regression. It builds the **committed tree**, not local edits, targeting Linux amd64. It writes separate listener, Studio and migration archives, their checksums and a revision manifest under a fresh `.local/rehearsal.*` directory. The two untagged local image IDs are not registry digests. The scratch images are packaging probes only; production trust roots, runtime settings, image signing, protected tags and rollback validation are outside this test. Remove only unused local image IDs from your own manifest when finished.

The manual read-only workflow is restricted to `main` and calls full regression before packaging. It neither publishes nor deploys. GitHub dispatch requires the workflow to land on the default branch first. A locally verified package is not evidence of a successful hosted dispatch.

## Historical M0–M2 delivery record

Scope: local development, one operator and one listener, synthetic assets only. Legacy baseline: `main@e57d125`. This is an engineering preview, not approval to replace a running installation. [Local setup](../README.md) · [Plan](../GO_REACT_REBUILD_PLAN.md) · [GitHub handoff](github.md)

## M0 — Evidence and decisions

[Static inventory](legacy.md) lists controller annotations, UI routes, WebSocket and scheduled jobs. It does not infer runtime permissions from UI code. The legacy baseline remains available via the `legacy/java-vue` branch and `legacy-java-vue` tag. The detached sibling worktree is for comparison, not for running live jobs.

| Area | Legacy entry | New contract / decision | Evidence or remaining gate |
|---|---|---|---|
| F01 | User login and admin client auth calls | `Login`, `AdminLogin`, `Me`, `Logout`; dedicated host, port, session namespace and CSRF token per role | Site separation tests. Only seeded accounts now. Registration, verification and old hashes are not migrated |
| F02/F03 | Home, singer, album, `/api/user/search`, admin lists | `Artists`, `AddArtist`, `Albums`, `AddAlbum`, `Draft`, `Studio`, `Publish`, `Search` | Live releases and a derived latest-tracks collection, not personalized ranking. Frontend `/admin/singer/page` differs from legacy `/api/admin/singer/list`; do not blindly alias routes |
| F04 | Song audio, lyrics and `/api/user/play/queue` | `Upload`, `Complete`, `UploadStatus`, `Grant`, `Queue`, `SaveQueue` | API smoke, Chromium path. Position in a versioned snapshot disambiguates repeated songs. The actual media plays through S3, not API buffering |
| F05/F06 | Playlists, favorites, listening, leaderboards | M3. Preserve order; hot by total, rising by difference, new by `[D-30,D)` from executable SQL | Confirm day boundary, inclusion of today's releases, daily counters and pending Redis totals before importing |
| F07–F09 | Follow, privacy, comments, feedback, `/ws` | M4. Keep private resources denied until policies are specified | Verify the direction of `FOLLOWERS`, recall period and deletions with two accounts before enabling |
| F10 | Dashboard, administrative controllers, jobs | M5. Publication is audited now; old schedulers stay disabled | Confirm permissions, old admin identity source and dashboard proxy behavior |

**Migration gate:** no authorized DDL export, storage inventory, live Redis snapshot, test credentials for the old service, or maintenance window was provided. Do not contact environments named in legacy configuration. Before real import record table and index definitions, enum samples, timezones, deleted/disabled records, password formats, volumes and orphan counts. Cross-check Redis-only increments against the last daily watermark. Verify object checksums, privacy, queue ordering and legacy login against isolated copies. Rehearse restore twice and agree on a cutover window. Never merge test records into a live library.

**Design review:** these are actual browser captures of local data, not approved visual baselines. Review the six views before further expansion: [Discover](previews/home.png), [Latest playlist](previews/collection.png), [Expanded player](previews/player.png), [Mobile queue](previews/mobile.png), [Studio catalog](previews/studio.png), [Publishing form](previews/publish.png). Check title overflow, playback continuity, contrast, touch targets and the ability to publish without help. Human sign-off, real devices and full dark/light visual regression are pending.

## M1 — Local foundation

- `server/cmd/{api,worker,setup}` share Go modules. The API binds two loopback listeners. Gin adapts a generated OpenAPI interface; domain services receive standard contexts. SQL migrations are versioned in Goose, catalog queries in sqlc. Redis holds revocable sessions and login counters. The seed command never overwrites existing account passwords.
- `web/apps/{listener,admin}` compile independently and share `web/packages/{ui,api-client}` in a pnpm workspace. Vite proxies each origin only to its own API. Session tokens are HttpOnly; CSRF tokens stay in memory. The HTTP-only cookie exception is for this loopback preview only.
- RustFS uses the private `jm-music-dev` bucket on host port 19000. Direct PUT URLs expire after five minutes, reads after fifteen. No access keys are embedded in browser bundles. For local use only, setup and services share storage credentials. Provision separate least-privilege identities and TLS before any shared deployment.
- The [GitHub handoff](github.md) lists review dependencies and classified issues. Inspect each PR's live checks separately. The screenshots and local evidence below were collected on the complete working tree, not on each intermediate branch.

## M2 — Publishing and listening

1. Studio creates an artist and associated album. Files go directly to private staging keys. Completion changes an owned pending row to queued. The Worker leases it using `SKIP LOCKED`, validates the actual bytes and promotes a new immutable object per attempt. Only the current lease may record readiness. It handles JPEG/PNG, plain UTF-8 lyrics, MP3 and canonical 16-bit PCM WAV in Go. The broader transcoding pipeline is deferred; this slice does not execute external codecs.
2. Draft creation checks ownership, kind and readiness. Only the draft owner can preview it. Publication and its audit event commit together. Search and playback grants check visibility independently. Searching by title, artist or album returns up to 100 tracks. Queue hydration requests older IDs separately.
3. The listener owns one audio element outside page navigation. Queue writes include the version; conflicting writes return 409. On reload the track and sequence are restored without autoplay. Plain lyrics and basic transport controls are available. Timed lyrics, download, MV, advanced queue editing and full playlist management are M3 work.

## Local verification and review scope

| Check | What it covers |
|---|---|
| `make bootstrap` twice | Empty database migration, existing volumes, account and bucket initialization |
| `make check` | Go vet and race tests, parameter boundaries, invalid media, queue validation, ESLint, formatting, Vitest, TypeScript and both builds |
| `make smoke` | Service-to-service permissions, direct PUT, repeated completion, draft isolation, preview, publish, search, private byte range, duplicate entries, stale writes and CSRF rejection |
| `make e2e` | Chrome publishing, preview, playback time across navigation, client-side grant renewal after advancing the browser clock, lyrics, reload without autoplay and layout widths 360–1440px |
| `govulncheck` and `pnpm audit` | Updated Go to 1.27.5, quic-go to 0.59.1 and the i18next packages after local advisories. Repeat scans reported no known findings. These checks are not a security sign-off. |
| `actionlint`, `.github/docs.py`, `.github/scope.py` | Local workflow lint, documentation links and selection logic only; not a GitHub-hosted run |

Self-review only. A real MySQL queue write initially failed; the fixed query binds JSON as UTF-8 and compares IDs byte-for-byte. The smoke test exercises both create and update paths. No production testing, legacy import, independent authorization review, migration approval or repository approval is claimed. Local test artifacts are disposable. Expired uploads and unreferenced verified objects need retention cleanup before long-running use. MP3 compatibility across devices, actual server-side expiration during an in-flight seek and failover under load still need testing.
