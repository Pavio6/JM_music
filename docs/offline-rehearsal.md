# Offline legacy rehearsal

This CLI stages a normalized, de-identified mapping and media copy. It does **not** connect to Java, MySQL, Redis, MinIO or the live application. It is not a production importer. Run from `server/` on a private volume with hard-link support. Mount the export read-only and choose a new sibling directory, never a directory under the export. No concurrent writers. Keep both directories out of Git, logs and CI artifacts.

```sh
go run ./cmd/import-legacy -mode preflight -source /private/export
go run ./cmd/import-legacy -mode import -source /private/export -stage /private/stage
go run ./cmd/import-legacy -mode resume -source /private/export -stage /private/stage
go run ./cmd/import-legacy -mode verify -source /private/export -stage /private/stage
go test -race ./cmd/import-legacy
```

`manifest.json` is a nonempty UTF-8 JSON array, small enough to fit in memory. Use unique JSON field names. Example without assets:

```json
[
  {"key":"song:71","id":"00000000000000000000000000000001","state":"draft","duration":"00:03:12","plays":12.0},
  {"key":"queue:4","id":"00000000000000000000000000000002","state":"private","refs":["song:71","song:71"],"current":1}
]
```

Keys use `kind:opaque_id`. Supported kinds: account, asset, artist, album, song, video, playlist, queue, follow, comment, feedback, thread, message, listen. Provide stable unique 32-hex target IDs. State is an opaque lowercase token, not an authorization decision. References must resolve; queue references are song-only, ordered, with a zero-based current index (zero for empty). Durations are `HH:MM:SS` or `HHH:MM:SS`; counts are nonnegative integral decimals without exponents. Assets require positive `bytes` and lowercase hex `sha256`; put the file beside the manifest under that digest. Use only approved opaque IDs and states. Never export credentials, temporary URLs, names, bodies, verifiers or sessions.

Preflight rejects the entire snapshot on an invalid mapping or object. Import pins the exact manifest hash, stages digest-verified objects and checksummed-by-comparison batches of 100 mappings, then writes `complete`. Resume validates existing checkpoints and fills missing ones without overwriting divergent bytes. Verify checks source and destination without writing. A partial directory without a snapshot marker must be quarantined and replaced with a new staging path. Interrupted `.partial-*` files are never inputs. Preserve failures for authorized investigation; never edit a manifest in place to force reconciliation.

The synthetic replay covers 101 rows across two batches. Production still requires authorized DDL and export adapters, actual business fields and state semantics, access checks, password compatibility, media probing, Redis watermarks, reconciliation by day/status, approved target writes and a timed recovery exercise. A successful offline check alone authorizes none of these.
