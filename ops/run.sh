#!/bin/bash
# Steps 2, 3 and 6 of docs/deploy.md after the first release: copies of the databases, settings that the old service did not
# know, the history of measurements. Every step can be repeated.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
settings=/opt/blog-backend/.env.production
key=/root/.ops-first-release.pem
cd /

release=$(systemctl show blog-backend -p WorkingDirectory --value)
case $release in
  /opt/blog-app/backend-releases/*) ;;
  *) echo "The service does not run a release in Go"; exit 1 ;;
esac

for name in blog_app dogs_teacher; do
  copy=/root/$name-$(date +%F).sql.gz
  [ -s "$copy" ] || sudo -u postgres pg_dump "$name" | gzip > "$copy"
  gzip -t "$copy"
  echo "The copy of $name: $(stat -c %s "$copy") bytes"
done

[ -e "$settings.node" ] || cp -p "$settings" "$settings.node"

# add NAME VALUE : a line for a setting that is not there yet. Single quotes: systemd takes the text between them as it is.
add() {
  if grep -q "^$1=" "$settings"; then
    echo "$1 is there already"
  else
    [ -z "$(tail -c 1 "$settings")" ] || echo >> "$settings"
    printf "%s='%s'\n" "$1" "$2" >> "$settings"
    echo "$1 is added"
  fi
}

openssl pkeyutl -decrypt -inkey "$key" -pkeyopt rsa_padding_mode:oaep -pkeyopt rsa_oaep_md:sha256 -in "$here/rules.key" -out "$here/k"
rules=$(openssl enc -d -aes-256-cbc -pbkdf2 -in "$here/rules.enc" -pass "file:$here/k")
[ "${rules:0:1}${rules: -1}" = '{}' ] || { echo "The rules are broken"; exit 1; }

add JWT_REFRESH_EXPIRES_IN 30d
add FINANCE_PERSONAL_RULES "$rules"

cd "$release"
gunzip -c "$here/latest.json.gz" > /root/latest.json
./release.sh run import-benchmarks /root/latest.json < /dev/null
./release.sh activate < /dev/null

echo "== after that"
curl -fsS http://127.0.0.1:7272/ping; echo
sudo -u postgres psql blog_app -Atc 'select count(*), max(published_at) from benchmark_snapshots' < /dev/null
journalctl -u blog-backend --since '-2 min' -o cat --no-pager | grep -E '"level":"(warn|error|fatal|panic)"' | grep -oE '"msg":"[^"]*"' | sort | uniq -c || true
