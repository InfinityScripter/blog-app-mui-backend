#!/bin/bash
# Puts a new secret of the Yandex application into the settings. The value comes encrypted for the key of this server.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
settings=/opt/blog-backend/.env.production
key=/root/.ops-first-release.pem
cd /

value() { sed -nE "s/^$1=//p" "$2" | tail -n 1 | tr -d "\r\n\"'"; }

# ask ID SECRET : what Yandex answers to a false code. It looks at the pair first: a wrong one is "invalid_client".
ask() {
  curl -s -m 20 https://oauth.yandex.ru/token --data @- <<< "grant_type=authorization_code&code=1&client_id=$1&client_secret=$2" \
    | grep -oE '"error": ?"[a-z_]+"' || echo "no answer"
}

secret=$(openssl pkeyutl -decrypt -inkey "$key" -pkeyopt rsa_padding_mode:oaep -pkeyopt rsa_oaep_md:sha256 -in "$here/yandex.key")
[[ $secret =~ ^[A-Za-z0-9_-]{20,64}$ ]] || { echo "The new value does not look like a secret"; exit 1; }

id=$(value YANDEX_CLIENT_ID "$settings")
old=$(value YANDEX_CLIENT_SECRET "$settings")
echo "The value is another one: $([ "$secret" != "$old" ] && echo yes || echo no)"
answer=$(ask "$id" "$secret")
echo "Yandex about the new pair: $answer"
echo "Yandex about the old pair: $(ask "$id" "$old")"
case $answer in
  *invalid_client*|"no answer") echo "Nothing is changed"; exit 1 ;;
esac

# The previous service has copies of the settings, they are needed for a return to it.
for file in "$settings" "$settings.node" /opt/blog-app/backend/.env; do
  [ -f "$file" ] || continue
  sed -i -f /dev/stdin "$file" <<< "s/^YANDEX_CLIENT_SECRET=.*/YANDEX_CLIENT_SECRET=$secret/"
  echo "$file: $([ "$(value YANDEX_CLIENT_SECRET "$file")" = "$secret" ] && echo new || echo "NOT changed")"
done

release=$(systemctl show blog-backend -p WorkingDirectory --value)
"$release/release.sh" activate < /dev/null
curl -fsS http://127.0.0.1:7272/ping; echo
rm -f /root/latest.json
