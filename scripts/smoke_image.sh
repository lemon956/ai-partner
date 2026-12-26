#!/usr/bin/env bash
# Use only disposable names, fake credentials and loopback HTTP.
set -euo pipefail
engine=${CONTAINER_ENGINE:-docker}
image=${1:?supply the local application image}
db_image=${PARTNER_DB_IMAGE:-pgvector/pgvector:pg17}
# 为每次镜像冒烟测试生成独立的容器、网络和卷名称，避免与正在运行的个人服务冲突。
group="partner-check-$(openssl rand -hex 6)"
token=$(openssl rand -hex 32)
password=$(openssl rand -hex 24)
admin_password=$(openssl rand -hex 24)
cookie_jar=$(mktemp)
cleanup(){
    rm -f -- "$cookie_jar"
    "$engine" rm -fv "$group-app" "$group-db" >/dev/null 2>&1 || true
    "$engine" volume rm "$group-config" >/dev/null 2>&1 || true
    "$engine" network rm "$group" >/dev/null 2>&1 || true
}
trap cleanup EXIT
"$engine" network create "$group" >/dev/null
"$engine" volume create "$group-config" >/dev/null
"$engine" run -d --name "$group-db" --network "$group" --network-alias db \
    -e POSTGRES_USER=partner -e POSTGRES_DB=partner -e POSTGRES_PASSWORD="$password" "$db_image" >/dev/null
for i in {1..45};do
    if "$engine" exec "$group-db" pg_isready -h 127.0.0.1 -U partner -d partner >/dev/null;then break;fi
    sleep 1
done
"$engine" run -d --name "$group-app" --network "$group" -p 127.0.0.1::8000 \
    -v "$group-config:/app/config" -e PARTNER_ACCESS_TOKEN="$token" \
    -e PARTNER_ADMIN_USERNAME=smoke -e PARTNER_ADMIN_PASSWORD="$admin_password" \
    -e PARTNER_DATABASE_URL='postgresql://partner@db:5432/partner?sslmode=disable' \
    -e POSTGRES_PASSWORD="$password" "$image" >/dev/null
base="http://$("$engine" port "$group-app" 8000/tcp|head -1)"
for i in {1..45}; do
    if curl -fs "$base/api/health" >/dev/null; then break; fi
    if [[ $("$engine" inspect --format '{{.State.Running}}' "$group-app") != true ]]; then break;fi
    sleep 1
done
# 从实际运行的容器检查版本、前端入口和管理端认证，不能仅凭容器已启动判定部署可用。
if ! curl -fsS "$base/api/health" | grep -Fq "\"version\":\"$(python3 scripts/image_compose.py --version)\""; then
    "$engine" logs --tail 8 "$group-app" >&2;exit 1
fi
for path in / /admin/; do curl -fsS "$base$path" | grep -q 'id="root"';done
[[ $(curl -sS -o /dev/null -w '%{http_code}' "$base/api/admin/config") == 401 ]]
[[ $(curl -sS -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $token" "$base/api/admin/config") == 403 ]]
printf '{"username":"smoke","password":"%s"}' "$admin_password" |
    curl -fsS -o /dev/null -c "$cookie_jar" -H 'Content-Type: application/json' --data-binary @- "$base/api/admin/auth/session"
curl -fsS -o /dev/null -b "$cookie_jar" "$base/api/admin/config"
echo "OK · health, PostgreSQL, PC Web, admin, authentication"

