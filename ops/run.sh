#!/bin/bash
# Reads the state of the server after the first release. Changes nothing except one new key pair for the next step.
set -uo pipefail
settings=/opt/blog-backend/.env.production
value() { sed -nE "s/^$1=//p" "$settings" | tail -n 1 | tr -d "\r\n\"'"; }

echo "== user $(id -un), $(uname -m), $(df -h --output=avail /opt | tail -1 | tr -d ' ') free"
echo "== service: $(systemctl is-active blog-backend), works from $(systemctl show blog-backend -p WorkingDirectory --value)"
echo "== unit"; systemctl cat blog-backend 2>/dev/null | grep -E '^(Environment|EnvironmentFile|ExecStart|User|Restart)' | sed -E 's/^(Environment="?[A-Za-z_]+)=.*/\1=<hidden>/'
echo "== names in the settings"; grep -oE '^[A-Z0-9_]+=' "$settings" | tr -d = | sort | tr '\n' ' '; echo
echo "== switches and terms"; grep -E '^(JWT_[A-Z_]*EXPIRES_IN|PD_COLLECTION_ENABLED|DOGS_BOOKING_ENABLED|AUTO_PUBLISH_[A-Z_]+)=' "$settings"
echo "== lines that systemd reads in another way than Node"; grep -nE '^ *export |=.*[$#\\]' "$settings" | cut -d= -f1
echo "== nginx"; grep -rhoE 'proxy_pass [^;]*7272[^;]*' /etc/nginx/ | sort | uniq -c
echo "== errors of nginx today: $(grep -cE 'upstream|connect\(\) failed' /var/log/nginx/error.log 2>/dev/null)"
echo "== errors of the service since the switch: $(journalctl -u blog-backend --since '2027-01-02 16:40' -o cat --no-pager 2>/dev/null | grep -cE '"level":"(error|panic|fatal)"')"
journalctl -u blog-backend --since '2027-01-02 16:40' -o cat --no-pager 2>/dev/null | grep -E '"level":"(error|panic|fatal|warn)"' | grep -oE '"msg":"[^"]*"' | sort | uniq -c | sort -rn | head -12
echo "== Yandex: the application is the published one: $([ "$(value YANDEX_CLIENT_ID)" = fe6bd0522c784f9ba904f31beb910fdf ] && echo yes || echo no), its secret is the published one: $([ "$(value YANDEX_CLIENT_SECRET | sha256sum | cut -c1-64)" = a19128b8038eb840d2c5c51f0278f02f99529b45e9f4e227491d9cd91bab2c0f ] && echo yes || echo no)"
echo "== databases"; sudo -u postgres psql -Atc "select datname, pg_size_pretty(pg_database_size(datname)) from pg_database where datname in ('blog_app', 'dogs_teacher')"
echo "== posts: $(sudo -u postgres psql blog_app -Atc 'select count(*) from posts'), too long: $(sudo -u postgres psql blog_app -Atc 'select count(*) from posts where char_length(title) > 300 or greatest(char_length(description), char_length(meta_title), char_length(meta_description)) > 1000 or char_length(content) > 50000'), with videos or frames: $(sudo -u postgres psql blog_app -Atc "select count(*) from posts where content ~* '<(iframe|video|embed|object)'")"
echo "== snapshots of measurements: $(sudo -u postgres psql blog_app -Atc 'select count(*), max(published_at) from benchmark_snapshots')"
echo "== copies of the databases"; ls -la /root/*.sql.gz 2>/dev/null | awk '{print $5, $9}'
echo "== releases"; ls /opt/blog-app/backend-releases; [ -d /opt/blog-app/backend ] && echo "Node is still there"

umask 077
key=/root/.ops-first-release.pem
[ -f "$key" ] || openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:4096 -out "$key" 2> /dev/null
echo "== key for the next step"; openssl pkey -in "$key" -pubout
