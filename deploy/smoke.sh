#!/bin/bash
# Looks at production from outside like a visitor: the API has posts and free time of teacher.dog, pages of the site open
# and show the posts.
# It only reads. .github/workflows/prod-smoke.yml runs it every 15 minutes, a person runs it after a deploy.

# shellcheck disable=SC2317,SC2329 # `check` calls functions by name.
set -euo pipefail

API_URL=${API_URL:-https://api.aifirst.us.com:8444}
SITE_URL=${SITE_URL:-https://aifirst.us.com}
# One request may meet a restart of a service, so a failed check has a second try.
PAUSE_SECONDS=${PAUSE_SECONDS:-15}

failed=0

# check NAME COMMAND... : the command puts the reason into $problem when it fails.
check() {
  local name=$1
  shift

  if "$@" || { sleep "$PAUSE_SECONDS" && "$@"; }; then
    echo "ok   $name"
  else
    echo "FAIL $name: $problem"
    failed=1
  fi
}

finds_a_post() {
  problem="no posts in $API_URL/api/post/list"
  post=$(curl --silent --fail --max-time 20 "$API_URL/api/post/list?limit=1" | jq --exit-status --raw-output '.posts[0].id // empty')
}

# opens URL
opens() {
  local code
  code=$(curl --silent --output /dev/null --write-out '%{http_code}' --max-time 20 "$1") || true
  problem="$1 answers $code"
  [ "$code" = 200 ]
}

# opens_on_the_site PATH : the page opens at its address or in a language: /news/ leads to /ru/news/ or /en/news/.
opens_on_the_site() {
  local code address
  read -r code address < <(
    curl --silent --location --output /dev/null --write-out '%{http_code} %{url_effective}\n' --max-time 25 "$SITE_URL$1"
  ) || true
  problem="$SITE_URL$1 leads to $address and answers $code"
  [ "$code" = 200 ] && [[ $address == "$SITE_URL$1" || $address =~ ^$SITE_URL/(ru|en)/ ]]
}

# An empty feed opens well too, but it has no links.
news_have_links() {
  local page
  problem="no links to posts in $SITE_URL/news/"
  page=$(curl --silent --location --max-time 25 "$SITE_URL/news/") || true
  [[ $page == */post/* ]]
}

post=
check 'the API has posts' finds_a_post

if [ -n "$post" ]; then
  check 'the API shows a post' opens "$API_URL/api/post/details?id=$post"
  check 'the site shows the same post' opens_on_the_site "/post/$post/"
fi

check 'the API shows free time of teacher.dog' opens "$API_URL/api/dogs/booking/slots"
check 'the home page' opens_on_the_site /
check 'the news' opens_on_the_site /news/
check 'the blog' opens_on_the_site /post/
check 'the news have links to posts' news_have_links

exit "$failed"
