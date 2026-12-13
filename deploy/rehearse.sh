#!/usr/bin/env bash
# Build only committed inputs: ignored .env files, local samples and old dist files must stay out.
set -euo pipefail
umask 077
cd "$(git rev-parse --show-toplevel)"
sha=$(git rev-parse HEAD)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p .local
out=$(mktemp -d "$PWD/.local/rehearsal.XXXXXXXX")
git archive "$sha" server web | tar -xf - -C "$work"
cd "$work"
( cd web && pnpm install --frozen-lockfile && pnpm build )
for app in listener admin; do
  test -s "web/apps/$app/dist/index.html"
  tar -czf "$out/$app.tar.gz" -C "web/apps/$app/dist" .
done
tar -czf "$out/migrations.tar.gz" -C server migrations
printf 'revision=%s\nmigration=%s\n' "$sha" "$(ls server/migrations/*.sql | LC_ALL=C sort | tail -1)" > "$out/manifest"
for app in api worker; do
  mkdir "$app"
  ( cd server && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=readonly -trimpath -o "../$app/service" "./cmd/$app" )
  docker build --network=none --platform=linux/amd64 --iidfile "$work/$app.id" \
    --label "org.opencontainers.image.revision=$sha" -f - "$app" <<'IMAGE'
FROM scratch
COPY --chmod=0555 service /service
USER 65532:65532
ENTRYPOINT ["/service"]
IMAGE
  image=$(<"$app.id")
  test "$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$image")" = "$sha"
  test "$(docker image inspect --format '{{.Config.User}}' "$image")" = '65532:65532'
  printf '%s=%s\n' "$app" "$image" >> "$out/manifest"
done
cd "$out"
for file in *.tar.gz; do tar -tzf "$file" >/dev/null; done
shasum -a 256 manifest *.tar.gz > SHA256SUMS
shasum -a 256 -c SHA256SUMS
printf 'Local rehearsal: %s\n' "$out"
awk '1' manifest SHA256SUMS
