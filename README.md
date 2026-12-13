# JM Music

[简体中文](README.zh-CN.md) · [Milestones and evidence](docs/milestones.md) · [API](contracts/openapi.yaml) · [Rebuild plan](GO_REACT_REBUILD_PLAN.md)

A local Go + React music studio and listener. This branch includes the [M3–M5 development preview](docs/milestones.md), not an accepted replacement for the legacy product. See the [offline staging guide](docs/offline-rehearsal.md) for synthetic migration tests. Keep it on loopback; see [Security](SECURITY.md). The original Java/Vue tree is available at `e57d125`.

## Run locally

Install Go 1.27.5+, Node.js 24, pnpm 11.10.0, Docker Compose v2+, Bash, Make, Python 3.10+ and OpenSSL. From this directory:

```sh
make bootstrap
make dev
```

Bootstrap creates an ignored `.env` with random local credentials, starts MySQL 8.4, Redis and RustFS, applies Goose migrations, seeds four accounts and generates original sample files. Re-running it does not change existing passwords. Keep `.env` with the volumes. Do not check it in or share it.

1. Open **[Studio](http://localhost:5174)**. Use `admin` and the local `ADMIN_PASSWORD` from `.env`. Add an artist, then an album. Type a title and select `.local/sample/orbit.wav`, `orbit.png`, and optionally `orbit.lrc`. Create a draft, preview it, then publish.
2. Open **[Listener](http://127.0.0.1:5173)**. Use `listener` and `LISTENER_PASSWORD`. Search by track, album or artist, play a result, open the queue and click the footer artwork. Click a timed lyric to seek, or cycle repeat all, repeat one and shuffle beside the transport controls. Reload to restore the queue and mode without autoplay. Shuffle history is local to the current session.
3. Use these exact origins. Separate hosts isolate cookies and the API rejects unexpected write origins. Port 8082 serves listeners, 8083 serves Studio. MySQL, Redis and private S3 use `127.0.0.1` ports 13306, 16379 and 19000 respectively.

Use Ctrl+C to stop the development processes, then `make stop` to stop the infrastructure without deleting volumes. Run `make bootstrap` again before restarting stopped containers. Vite supports HMR; restart `make dev` after Go changes.

## Verify

- `make check`: Go vet, race-enabled tests, web lint, unit tests, type checking and builds.
- `make smoke`: run API, storage, privacy and concurrency checks against the running local stack.
- `make e2e`: run Playwright against the running stack with Google Chrome installed. For bundled Chromium use `cd web && pnpm exec playwright install chromium`, then run `CI=true make e2e` from the root.
- `make tools && make generate`: install pinned local generators and refresh sqlc, Gin and TypeScript contracts. Do not edit generated files directly.

**Use disposable local test data.** Smoke and browser checks create tracks, comments, messages and play events, change queues and profile visibility, and briefly disable and re-enable the second listener, revoking existing sessions. Re-run `make bootstrap` to upgrade local test volumes. Use `second` (`SECOND_PASSWORD`) in another browser profile and `auditor` (`AUDITOR_PASSWORD`) for read-only Studio checks. They never use real accounts. No production deployment or legacy data import is included.
