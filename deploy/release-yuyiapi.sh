#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

repo=https://github.com/pzld/yuyiapi.git
deploy_dir=${YUYI_DEPLOY_DIR:-/opt/yuyiapi/deploy}
backup_dir=${YUYI_BACKUP_DIR:-/opt/yuyiapi/backups}
site_url=${YUYI_SITE_URL:-https://yuyiapi.com}
site_url=${site_url%/}
compose_file=compose.yuyiapi.yml
service=yuyiapi
postgres=yuyiapi-postgres
ref=saas
image=
check_only=0

fail() {
  printf '发布失败：%s\n' "$*" >&2
  exit 1
}

usage() {
  cat <<'HELP'
羽翼生产发布脚本。在生产服务器的 Workbench 终端运行。

  sudo bash ./release-yuyiapi.sh                   构建并发布 GitHub saas 最新提交
  sudo bash ./release-yuyiapi.sh --ref <完整提交SHA>  发布指定提交
  sudo bash ./release-yuyiapi.sh --check           检查当前部署配置和网站
  sudo bash ./release-yuyiapi.sh --image <镜像标签>   发布已导入服务器的 YuYiAPI 镜像

发布前备份 PostgreSQL、.env、Compose 和 Caddy 配置。切换失败时恢复原镜像和
Compose，数据库备份留供单独恢复。--image 使用完整提交 SHA 作为镜像的
org.opencontainers.image.revision 标签，且二进制版本信息需包含同一提交。
HELP
}

while (( $# )); do
  case "$1" in
    --ref)   (( $# >= 2 )) || fail '--ref 缺少参数'; ref=$2; shift ;;
    --image) [[ -n "${2:-}" ]] || fail '--image 缺少参数'; image=$2; shift ;;
    --check) check_only=1 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "未知参数 $1" ;;
  esac
  shift
done
[[ "$ref" == saas || "$ref" =~ ^[a-f0-9]{40}$ ]] || fail '--ref 仅接受 saas 或完整的 40 位提交 SHA'
[[ -z "$image" || "$ref" == saas ]] || fail '请选择 --ref 或 --image'
[[ "$image" != -* ]] || fail '镜像标签不能以 - 开头'

cd "$deploy_dir"
for file in "$compose_file" .env Caddyfile.yuyiapi; do
  [[ -f "$file" ]] || fail "缺少生产文件 $deploy_dir/$file"
done

compose=(docker compose --env-file .env -p yuyiapi)
curl_args=(--fail --silent --show-error --max-time 12)
if [[ "$site_url" == https://yuyiapi.com ]]; then
  curl_args+=(--resolve yuyiapi.com:443:127.0.0.1)
fi

check_site() {
  local asset content_type
  curl "${curl_args[@]}" "$site_url/health" |
    python3 -c 'import json, sys; sys.exit(json.load(sys.stdin).get("status") != "ok")' || return 1
  asset=$(curl "${curl_args[@]}" "$site_url/" | python3 -c '
import re, sys
match = re.search(r"""<script[^>]+src=["\x27](/assets/[^"\x27]+\.(?:m?js))["\x27]""", sys.stdin.read())
if not match:
    sys.exit("首页没有找到编译后的入口脚本")
print(match[1])
  ') || return 1
  content_type=$(curl "${curl_args[@]}" -o /dev/null -w '%{content_type}' "$site_url$asset") || return 1
  case "$content_type" in
    text/javascript*|application/javascript*|application/x-javascript*) return 0 ;;
    *) printf '首页入口脚本的 Content-Type 异常：%s\n' "$content_type" >&2; return 1 ;;
  esac
}

image_in_compose() {
  "${compose[@]}" -f "$1" config --format json |
    python3 -c 'import json, sys; print(json.load(sys.stdin)["services"]["yuyiapi"]["image"])'
}

read_current() {
  previous=$(image_in_compose "$compose_file")
  previous_id=$(docker image inspect --format '{{.Id}}' "$previous")
  [[ "$(docker inspect --format '{{.Image}} {{.State.Health.Status}}' "$service")" == "$previous_id healthy" ]] ||
    fail '当前容器不健康，或运行镜像与 Compose 配置不一致'
  check_site || fail '当前站点健康检查未通过'
}

if (( check_only )); then
  read_current
  printf 'CHECK_OK %s %s\n' "$site_url" "$previous"
  exit 0
fi

mkdir -p "$backup_dir"
exec 9>"$backup_dir/.deploy.lock"
flock -n 9 || fail '另一个发布正在运行'
read_current

source_dir=
next=
backup=
rollback=0
finish() {
  local status=$?
  trap - EXIT
  trap '' HUP INT TERM
  set +e
  if (( rollback )); then
    printf '切换失败，恢复镜像 %s\n' "$previous" >&2
    if cp -p "$backup/$compose_file" "$next" &&
      mv -f "$next" "$compose_file" &&
      "${compose[@]}" -f "$compose_file" up -d --no-deps --pull never --wait --wait-timeout 120 "$service" &&
      [[ "$(docker inspect --format '{{.Image}}' "$service")" == "$previous_id" ]] &&
      check_site; then
      printf 'ROLLBACK_OK %s\n' "$previous" >&2
    else
      printf 'ROLLBACK_REQUIRES_CHECK %s\n' "$backup" >&2
    fi
  fi
  if [[ -n "$next" ]]; then rm -f "$next"; fi
  if [[ -n "$source_dir" ]]; then rm -rf "$source_dir"; fi
  exit "$status"
}
trap finish EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

previous_revision=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$previous")
if [[ -n "$image" ]]; then
  revision=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$image")
else
  source_dir=$(mktemp -d)
  git -C "$source_dir" init --quiet
  git_ref=$ref
  if [[ "$ref" == saas ]]; then git_ref=refs/heads/saas; fi
  git -C "$source_dir" fetch --quiet --depth=1 "$repo" "$git_ref"
  revision=$(git -C "$source_dir" rev-parse 'FETCH_HEAD^{commit}')
  [[ "$ref" == saas || "$revision" == "$ref" ]] || fail 'Git 提交与指定版本不符'
  image="yuyiapi:$revision"
fi
[[ "$revision" =~ ^[a-f0-9]{40}$ ]] || fail '镜像缺少完整的提交 SHA 标签'

if [[ "$revision" == "$previous_revision" ]]; then
  printf 'ALREADY_DEPLOYED %s\n' "$revision"
  exit 0
fi

if [[ -n "$source_dir" ]] && ! docker image inspect "$image" >/dev/null 2>&1; then
  git -C "$source_dir" checkout --quiet --detach "$revision"
  printf '正在构建 %s\n' "$revision"
  docker build --platform linux/amd64 \
    --build-arg "COMMIT=$revision" \
    --build-arg 'GOPROXY=https://proxy.golang.org,direct' \
    --build-arg 'GOSUMDB=sum.golang.org' \
    --label "org.opencontainers.image.revision=$revision" \
    --tag "$image" "$source_dir"
fi

[[ "$(docker image inspect --format '{{.Os}}/{{.Architecture}} {{index .Config.Labels "org.opencontainers.image.revision"}}' "$image")" == "linux/amd64 $revision" ]] ||
  fail '镜像架构或提交标签与发布版本不符'
new_id=$(docker image inspect --format '{{.Id}}' "$image")
version=$(docker run --rm --network none --cap-drop ALL --user 1000:1000 --entrypoint /app/sub2api "$image" -version 2>&1)
[[ "$version" == *"commit: $revision,"* ]] || fail '镜像内的二进制提交与发布版本不符'

backup=$(mktemp -d "$backup_dir/cutover-${revision:0:12}-$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX")
cp -p "$compose_file" .env Caddyfile.yuyiapi "$backup/"
printf '%s %s\n' "$previous" "$previous_id" > "$backup/previous-image"
docker exec "$postgres" sh -c 'exec pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$backup/database.dump"
test -s "$backup/database.dump"
docker exec -i "$postgres" pg_restore --list < "$backup/database.dump" > "$backup/database.contents"
test -s "$backup/database.contents"
printf 'BACKUP_OK %s\n' "$backup"

next=$(mktemp "./${compose_file}.next.XXXXXX")
cp -p "$compose_file" "$next"
python3 - "$next" "$previous" "$image" <<'PY'
import sys
from pathlib import Path

path, previous, image = sys.argv[1:]
config = Path(path)
text = config.read_text()
line = f"\n  yuyiapi:\n    image: {previous}\n"
if text.count(line) != 1:
    sys.exit("Compose 中的 yuyiapi 镜像行与现有生产格式不一致")
config.write_text(text.replace(line, f"\n  yuyiapi:\n    image: {image}\n", 1))
PY
[[ "$(image_in_compose "$next")" == "$image" ]] || fail '新 Compose 配置没有解析为预期镜像'

rollback=1
mv -f "$next" "$compose_file"
"${compose[@]}" -f "$compose_file" up -d --no-deps --pull never --wait --wait-timeout 120 "$service"
[[ "$(docker inspect --format '{{.Image}} {{.State.Health.Status}}' "$service")" == "$new_id healthy" ]] ||
  fail '新容器的镜像或健康状态不符'
check_site || fail '新版本的网站或前端入口脚本检查失败'
rollback=0
printf 'DEPLOY_OK %s %s\n' "$revision" "$site_url"
