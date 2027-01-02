#!/bin/bash
# Runs on the server. A release is a folder /opt/blog-app/backend-releases/<time>-<commit> with the binary `app`
# and its own copy of this script.
#
#   release.sh activate        switch the service to this release and to the current environment file,
#                              or return the previous version when it does not work
#   release.sh run <command>   run a command of the binary with the environment of the service
#
# The systemd unit belongs to the old Node backend and stays as it is. A drop-in next to it replaces the program,
# so without the drop-in the unit starts Node again.
set -euo pipefail

UNIT=blog-backend
KEEP_RELEASES=5
# release_test.sh has its own values for these four.
ROOT=${DEPLOY_ROOT:-}
ADDRESS=${DEPLOY_ADDRESS:-http://127.0.0.1:7272}
WAIT_SECONDS=${DEPLOY_WAIT_SECONDS:-40}
WATCH_SECONDS=${DEPLOY_WATCH_SECONDS:-10}

ENVIRONMENT_FILE=$ROOT/opt/blog-backend/.env.production
DROP_IN=$ROOT/etc/systemd/system/$UNIT.service.d/release.conf
RELEASE=$(cd "$(dirname "$0")" && pwd)
RELEASES=$(dirname "$RELEASE")

activate() {
  # When the connection breaks, the next line of output fails instead of killing the script, and the rollback works.
  trap '' PIPE

  exec 9> "$RELEASES/.lock"
  flock --nonblock 9 || stop "Another deploy is running"

  [ -r "$ENVIRONMENT_FILE" ] || stop "There is no file $ENVIRONMENT_FILE, the service is not touched"

  # This finds a mistake in the environment while the current version still works. It also applies migrations.
  run check || stop "The release cannot start, the service is not touched"

  # The service reads a copy, so the previous version returns with the environment that it had.
  environment_copy=$(mktemp "$RELEASE/env.XXXXXX")
  cat "$ENVIRONMENT_FILE" > "$environment_copy"

  # Everything is on the disk before the switch, so a full disk stops neither the switch nor the rollback in the middle.
  # systemd reads only *.conf. There is no previous drop-in when the unit runs Node.
  mkdir -p "$(dirname "$DROP_IN")"
  print_drop_in > "$DROP_IN.new"
  previous=$DROP_IN.previous
  rm -f "$previous"
  [ ! -e "$DROP_IN" ] || cp "$DROP_IN" "$previous"

  started=$(date +%s)
  problem="the service does not restart"
  # From here every failure returns the previous version, also a broken connection.
  trap roll_back EXIT
  mv "$DROP_IN.new" "$DROP_IN"
  restart
  program=$(main_pid)
  is_release_stable || exit 1
  trap - EXIT

  # The mark goes first: without a connection the next line ends the script.
  touch "$RELEASE/passed"
  echo "The service works on the release $(basename "$RELEASE")"
  delete_old_releases
  run seed-changelog --apply || echo "The changelog is not filled, the next deploy tries again. The service is fine"
}

roll_back() {
  # The rollback goes on when one of its steps fails.
  set +e
  echo "The release does not work: $problem"
  # The log of a deploy is public, so it gets only lines of the Go service and of systemd after the switch.
  journalctl --unit "$UNIT" --identifier app --identifier systemd --since "@$started" --no-pager --lines 40 --output cat

  if [ -e "$previous" ]; then mv "$previous" "$DROP_IN"; else rm -f "$DROP_IN"; fi
  restart

  if wait_until are_posts_readable; then
    echo "The previous version works again"
  else
    echo "The previous version does not work either: $problem. Look at the server now"
  fi

  exit 1
}

print_drop_in() {
  cat << EOF
# Written by release.sh. Without this file the unit starts the old Node backend.
[Unit]
# The service exits when its database is not ready, for example after a reboot. It tries again until it works.
StartLimitIntervalSec=0

[Service]
ExecStartPre=
ExecStart=
# APP_ENV stands here because a line in EnvironmentFile is stronger than Environment.
ExecStart=/usr/bin/env APP_ENV=production $RELEASE/app
WorkingDirectory=$RELEASE
EnvironmentFile=
EnvironmentFile=$environment_copy
SyslogIdentifier=app
Restart=always
RestartSec=3
EOF
}

restart() {
  systemctl daemon-reload
  systemctl restart "$UNIT"
}

# wait_until CHECK : repeats the check until it passes or the time is over.
wait_until() {
  local deadline=$((SECONDS + WAIT_SECONDS))

  until "$1"; do
    [ "$SECONDS" -lt "$deadline" ] || return 1
    sleep 1
  done
}

# A program may give good answers and die a few seconds later, so there are two looks at it.
is_release_stable() {
  wait_until is_release_ready_or_dead && is_alive && sleep "$WATCH_SECONDS" && is_release_ready
}

# There is nothing to wait for when the program has died.
is_release_ready_or_dead() {
  ! is_alive || is_release_ready
}

is_release_ready() {
  is_alive && get /ping && are_posts_readable && get /api/dogs/booking/slots
}

# systemd starts a dead program again, so good answers alone do not prove that it is alive: it must be the same process.
is_alive() {
  problem="the program stops by itself"
  [ "$program" != 0 ] && [ "$(main_pid)" = "$program" ]
}

# 0 when nothing runs.
main_pid() {
  systemctl show "$UNIT" --property MainPID --value
}

# Node passes this check too, it only has no /ping.
are_posts_readable() {
  local id='"_id":"([^"]+)"'

  get '/api/post/list?limit=1' || return 1
  problem="there are no posts, it looks like a wrong database"
  # The first "_id" is the id of the post, its comments have only "id".
  [[ $answer =~ $id ]] || return 1
  get "/api/post/details?id=${BASH_REMATCH[1]}"
}

# get PATH : saves the body of a successful answer in $answer.
get() {
  problem="no good answer from $1"
  answer=$(curl --silent --fail --max-time 5 "$ADDRESS$1")
}

# Keeps the newest releases that passed the check and the previous one: a person may return to it when newer ones are bad.
# Failed ones, broken uploads and old copies of the environment go away.
delete_old_releases() {
  # Names begin with the time, so the newest folder is the last one.
  local folders=("$RELEASES"/*/) folder kept=0 i

  for ((i = ${#folders[@]} - 1; i >= 0; i--)); do
    folder=${folders[i]}

    # After a return by hand a newer folder may be the next deploy, it only waits for its turn.
    [[ $folder > $RELEASE/ ]] && continue

    if grep -qsF "$folder" "$previous" || [[ -e ${folder}passed && $kept -lt $KEEP_RELEASES ]]; then
      kept=$((kept + 1))
    else
      rm -rf "$folder"
    fi
  done

  find "$RELEASE" -name 'env.*' ! -path "$environment_copy" -delete
}

# systemd reads the environment file here in the same way as for the service.
run() {
  systemd-run --quiet --wait --pipe --collect \
    --property="EnvironmentFile=$ENVIRONMENT_FILE" --property="WorkingDirectory=$PWD" \
    /usr/bin/env APP_ENV=production "$RELEASE/app" "$@"
}

stop() {
  echo "$1" >&2
  exit 1
}

if [ "${1:-}" = activate ]; then
  activate
elif [ "${1:-}" = run ] && [ $# -gt 1 ]; then
  run "${@:2}"
else
  stop "Usage: release.sh activate | release.sh run <command>"
fi
