#!/bin/sh
# Exercise the local image through the shipped Compose configuration. Each run
# gets private volumes and a random loopback port. Keep setup tokens out of CI.
set -eu
cd "$(dirname "$0")/.."
export ZLIB_IMAGE="${1:?usage: sh scripts/docker-smoke.sh IMAGE}" ZLIB_PORT=0
# Never inherit the operator's proxy or mail settings.
unset ZLIB_PROXY ZLIB_KINDLE_DEVICES ZLIB_KINDLE_TO ZLIB_KINDLE_FROM ZLIB_SMTP_HOST ZLIB_SMTP_PORT ZLIB_SMTP_SECURITY ZLIB_SMTP_PWD
project="zlib-smoke-$(date +%s)-$$"
work=$(mktemp -d)
# A first install should work from a Compose environment file alone.
cat >"$work/.env" <<'EOF'
ZLIB_PROXY=http://proxy.example:3128
ZLIB_KINDLE_TO=reader@kindle.com
ZLIB_KINDLE_FROM=user@example.com
ZLIB_SMTP_HOST=smtp.example.com
ZLIB_SMTP_PORT=465
ZLIB_SMTP_PWD=fixture-smtp
EOF
compose() { docker compose --env-file "$work/.env" -f compose.yaml -p "$project" "$@"; }
trap 'compose down --volumes; rm -rf "$work"' EXIT
request() { curl -q -fsS --max-time 10 --noproxy '*' -b "$work/cookies" "$@"; }
get() { request "$origin$1"; }

start() {
  compose up -d --pull never "$@"
  id=$(compose ps -q zlib)
  docker inspect -f '{{.Config.User}} {{.HostConfig.ReadonlyRootfs}}' "$id" | grep -qx '1000:1000 true'
  origin="http://$(compose port zlib 18765)"
  case "$origin" in
    http://127.0.0.1:*) ;;
    *) echo 'Expected a loopback port' >&2; exit 1 ;;
  esac
  for attempt in $(seq 1 20); do
    if get /healthz 2>/dev/null | grep -q '"ok":true'; then return; fi
    sleep 1
  done
  echo 'Container did not become healthy' >&2
  exit 1
}

start
get /api/v1/session | grep -q '"setup":true'
index=$(get /)
printf '%s\n' "$index" | grep -q 'id="root"'
[ "$(get /settings/security)" = "$index" ]
request -D "$work/headers" "$origin/assets/licenses.txt" | grep -F '@animate-ui/react' >/dev/null
grep -iq '^Cache-Control: no-store' "$work/headers"
grep -iq '^Content-Type: text/plain' "$work/headers"
for ext in js css svg; do
  paths=$(printf '%s\n' "$index" | grep -Eo "/assets/[A-Za-z0-9_.-]+\\.$ext")
  for path in $paths; do
    type=$(request -D "$work/headers" -o /dev/null -w '%{content_type}' "$origin$path")
    grep -iq '^Cache-Control: public, max-age=31536000, immutable' "$work/headers"
    case "$ext:$type" in
      js:*javascript*|css:text/css*|svg:image/svg+xml*) ;;
      *) echo "Invalid content type for $path: $type" >&2; exit 1 ;;
    esac
  done
done

# Pass tokens through stdin to keep them out of CI logs and command lines.
# The cookie jar lives only for this temporary project.
login() {
  request -c "$work/cookies" -H 'X-Zlib-Web: 1' -H 'Content-Type: application/json' \
    --data-binary @- "$origin/api/v1/session" | grep -qx true
}
mutate() {
  get /api/v1/session | sed -n 's/.*"csrf":"\([^"]*\)".*/X-CSRF-Token: \1/p' |
    request -X "$1" -H @- -H 'X-Zlib-Web: 1' -H 'Content-Type: application/json' \
      --data "$3" "$origin/api/v1/$2" | grep -qx true
}
check_kindle() {
  get /api/v1/settings >"$work/settings"
  grep -q '"ready":true' "$work/settings"
  grep -q '"to":"reader@kindle.com"' "$work/settings"
  grep -q '"from":"user@example.com"' "$work/settings"
  grep -q '"smtp_host":"smtp.example.com"' "$work/settings"
  grep -Eq "\"smtp_port\":$1[,}]" "$work/settings"
  grep -q "\"security\":\"$2\"" "$work/settings"
  if grep -q 'fixture-smtp' "$work/settings"; then echo 'SMTP password exposed' >&2; exit 1; fi
}
docker logs "$id" 2>&1 |
  sed -n 's/^One-time setup token: \([A-Za-z0-9_-]*\)$/{"Token":"\1","Password":"fixture-admin"}/p' | login
check_kindle 465 tls
# Verify deployment settings without contacting the proxy.
check_proxy() {
  grep -q '"proxyEnv":true' "$work/settings"
  grep -q "\"proxySource\":\"$1\"" "$work/settings"
  if grep -q 'proxy.example' "$work/settings"; then echo 'Proxy URL exposed' >&2; exit 1; fi
}
check_proxy environment
mutate PUT settings '{"Options":{"Theme":"dark","Locale":"en","View":"list"}}'
echo fixture >"$work/fixture.epub"
# docker cp preserves the mode but makes root the file owner.
chmod 644 "$work/fixture.epub"
docker cp "$work/fixture.epub" "$id:/downloads/fixture.epub"

# Replacing the container tests that the volumes outlive the process
# while browser sessions expire.
# Shell overrides must win over the file and the previous Web preferences.
export ZLIB_PROXY=socks5://rotated.proxy.example:1080
export ZLIB_SMTP_PORT=2525 ZLIB_SMTP_SECURITY=tls ZLIB_SMTP_PWD=fixture-smtp-rotated
start --force-recreate
get /api/v1/session | grep -q '"authenticated":false'
get /api/v1/session | grep -q '"setup":false'
echo '{"Password":"fixture-admin"}' | login
check_kindle 2525 tls
check_proxy environment
grep -q '"Theme":"dark"' "$work/settings"
# A deliberate system proxy selection survives a restart with ZLIB_PROXY set.
mutate PUT settings '{"Proxy":"","Options":{"Theme":"dark","Locale":"en","View":"list"}}'
export ZLIB_KINDLE_TO=""
export ZLIB_KINDLE_DEVICES='[{"id":"desk","name":"Desk","email":"reader@kindle.com","default":true},{"id":"travel","name":"Travel","email":"test@example.org","default":false}]'
start --force-recreate
echo '{"Password":"fixture-admin"}' | login
get /api/v1/settings >"$work/settings"
grep -q '"ready":true' "$work/settings"
grep -q '"id":"desk"' "$work/settings"
grep -q '"id":"travel"' "$work/settings"
check_proxy system
grep -q '"Proxy":false' "$work/settings"
mutate PUT settings '{"UseProxyEnv":true,"Options":{"Theme":"dark","Locale":"en","View":"list"}}'
get /api/v1/settings >"$work/settings"
check_proxy environment
get '/api/v1/files/download?path=fixture.epub' | grep -qx fixture
mutate DELETE files '{"Path":"fixture.epub"}'
echo 'Container health, embedded assets, proxy settings, Kindle setup, session reset and volume persistence passed.'
