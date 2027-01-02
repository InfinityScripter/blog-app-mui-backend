#!/bin/bash
# Checks release.sh without a server: a temporary folder instead of /, programs from testdata/bin instead of systemd
# and testdata/app instead of the service. It needs bash, curl and python3.
set -euo pipefail
cd "$(dirname "$0")"

FAKE_PORT=$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')
DEPLOY_ROOT=$(mktemp -d)
export FAKE_PORT DEPLOY_ROOT DEPLOY_ADDRESS=http://127.0.0.1:$FAKE_PORT DEPLOY_WAIT_SECONDS=3 DEPLOY_WATCH_SECONDS=0.5
export PATH=$PWD/testdata/bin:$PATH

releases=$DEPLOY_ROOT/opt/blog-app/backend-releases
environment=$DEPLOY_ROOT/opt/blog-backend/.env.production
drop_in=$DEPLOY_ROOT/etc/systemd/system/blog-backend.service.d/release.conf
trap 'systemctl stop; rm -rf "$DEPLOY_ROOT"' EXIT

# create FOLDER MODE : puts the fake program there. The modes are described in testdata/app.
create() {
  mkdir -p "$1"
  cp testdata/app "$1"
  echo "$2" > "$1/mode"
}

# upload NAME MODE and deploy NAME MODE : do what the workflow does.
upload() {
  create "$releases/$1" "$2"
  cp release.sh "$releases/$1"
}

deploy() {
  upload "$1" "$2"
  activate "$1"
}

activate() {
  code=0
  "$releases/$1/release.sh" activate > "$DEPLOY_ROOT/output" 2>&1 || code=$?
}

# Nobody reads the output, like after a broken connection.
activate_without_connection() {
  code=0
  "$releases/$1/release.sh" activate 2>&1 | true || code=$?
}

# expect TEXT WANT GOT
expect() {
  if [ "$2" != "$3" ]; then
    echo "FAIL $1: want '$2', got '$3'. The output of release.sh:"
    cat "$DEPLOY_ROOT/output"
    exit 1
  fi
  echo "ok   $1"
}

# The folder of the program that answers now, and the exit code of release.sh.
state() {
  local folder
  # The start takes a moment.
  folder=$(curl --silent --retry 5 --retry-connrefused --retry-delay 1 "$DEPLOY_ADDRESS/who" | sed -E 's/.*"folder":"([^"]*)".*/\1/')
  echo "$folder works, exit code $code"
}

kept() {
  (cd "$releases" && echo *)
}

# found TEXT : says whether the output has it.
found() {
  grep -q "$1" "$DEPLOY_ROOT/output" && echo yes || echo no
}

mkdir -p "$DEPLOY_ROOT/opt/blog-backend" "$releases"
# The wrong APP_ENV must not win.
printf 'JWT_SECRET=first\nAPP_ENV=local\n' > "$environment"
create "$DEPLOY_ROOT/opt/blog-app/backend" node
code=0
systemctl restart
expect 'before the first deploy there is Node' 'backend works, exit code 0' "$(state)"

SECONDS=0
DEPLOY_WAIT_SECONDS=60 deploy 01 crash
expect 'nobody waits for a dead release' yes "$([ "$SECONDS" -lt 30 ] && echo yes || echo no)"
expect 'the first release crashes, Node returns' 'backend works, exit code 1' "$(state)"
expect 'there is no drop-in after that' no "$([ -e "$drop_in" ] && echo yes || echo no)"
expect 'the output names the reason' yes "$(found 'the program stops by itself')"
expect 'the log of the release is in the output' yes "$(found 'the release crashed')"
expect 'the lines of systemd too' yes "$(found 'Main process exited')"
expect 'the log of Node is not there' no "$(found 'the last line of Node')"

pid=$(cat "$DEPLOY_ROOT/pid")
deploy 02 wrong-environment
expect 'a mistake in the environment stops the deploy' 'backend works, exit code 1' "$(state)"
expect 'the service was not restarted' "$pid" "$(cat "$DEPLOY_ROOT/pid")"
expect 'the output names the mistake' yes "$(found 'JWT_SECRET is not set')"

mv "$environment" "$environment.away"
deploy 02 good
mv "$environment.away" "$environment"
expect 'without the environment file the service was not restarted' "$pid" "$(cat "$DEPLOY_ROOT/pid")"
expect 'the output explains it' yes "$(found 'There is no file')"

deploy 03 good
expect 'a good release replaces Node' '03 works, exit code 0' "$(state)"
expect 'it has the variables of the file and its own APP_ENV' '{"folder":"03","secret":"first","environment":"production"}' \
  "$(curl --silent "$DEPLOY_ADDRESS/who")"
expect 'the check and the changelog have them too' '03 production first check,03 production first seed-changelog --apply' \
  "$(tail -n 2 "$DEPLOY_ROOT/commands" | paste -sd ,)"
expect 'failed releases are deleted' 03 "$(kept)"

for reason in 'node:no good answer from /ping' 'no-posts:there are no posts' \
  'broken-post:no good answer from /api/post/details' 'broken-booking:no good answer from /api/dogs/booking/slots' \
  'dies-later:the program stops by itself'; do
  deploy 04 "${reason%%:*}"
  expect "a release with the mistake ${reason%%:*} gives way to the previous one" '03 works, exit code 1' "$(state)"
  expect 'the output names the reason' yes "$(found "${reason#*:}")"
done

expect 'the output has no lines from the time before the switch' no "$(found 'the release crashed')"

echo 'HTTP_LISTEN_ADDRESS=127.0.0.1:7273' >> "$environment"
deploy 05 good
expect 'the previous version returns with its own environment' '03 works, exit code 1' "$(state)"
printf 'JWT_SECRET=second\n' > "$environment"
activate 03
expect 'the same release takes a changed environment' '{"folder":"03","secret":"second","environment":"production"}' \
  "$(curl --silent "$DEPLOY_ADDRESS/who")"
expect 'only one copy of the environment stays, and only root reads it' 600 "$(stat -c %a "$releases"/03/env.*)"

upload 06 crash
activate_without_connection 06
expect 'the rollback does not need a connection' '03 works, exit code 1' "$(state)"

exec 8> "$releases/.lock"
flock 8
deploy 07 good
expect 'two deploys do not run together' '03 works, exit code 1' "$(state)"
expect 'the output explains it' 'Another deploy is running' "$(cat "$DEPLOY_ROOT/output")"
exec 8>&-

upload 08 good
activate_without_connection 08
expect 'a good release works without a connection too' '08 works' "$(state | cut -d , -f 1)"
expect 'it passed the check' yes "$([ -e "$releases/08/passed" ] && echo yes || echo no)"

deploy 09 broken-changelog
expect 'a broken changelog is not a reason to return' '09 works, exit code 0' "$(state)"

for number in 10 11 12; do deploy "$number" good; done
expect 'the last release works' '12 works, exit code 0' "$(state)"
expect 'five releases stay' '08 09 10 11 12' "$(kept)"

upload 13 good
activate 08
expect 'an older release returns by hand' '08 works, exit code 0' "$(state)"
expect 'nothing is deleted after that, also the next release' '08 09 10 11 12 13' "$(kept)"

activate 13
expect 'the release that was returned by hand stays when the next one works' '08 09 10 11 12 13' "$(kept)"

kill -9 "$(cat "$DEPLOY_ROOT/main_pid")"
expect 'a dead service starts again' '13 works, exit code 0' "$(state)"

"$releases/13/release.sh" run relevance-summary --days 14
expect 'a command has the environment of the service' '13 production second relevance-summary --days 14' \
  "$(tail -n 1 "$DEPLOY_ROOT/commands")"

rm "$drop_in"
systemctl daemon-reload
systemctl restart
expect 'without the drop-in there is Node again' 'backend works, exit code 0' "$(state)"
deploy 14 crash
expect 'then a failed release returns Node and not an older release' 'backend works, exit code 1' "$(state)"

echo broken-post > "$DEPLOY_ROOT/opt/blog-app/backend/mode"
deploy 15 crash
expect 'the output says when the previous version does not work either' yes \
  "$(found 'The previous version does not work either: no good answer from /api/post/details')"

echo 'release.sh works'
