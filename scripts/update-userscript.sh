#!/bin/bash
# Обновить скрипт TizenTube (из npm-пакета @foxreis/tizentube через jsDelivr).
# Версию можно закрепить: VERSION=1.15.2 ./scripts/update-userscript.sh
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/_env.sh"
VERSION="${VERSION:-latest}"
if [ "$VERSION" = latest ]; then
  VERSION=$(curl -s https://data.jsdelivr.com/v1/package/npm/@foxreis/tizentube | python3 -c 'import sys,json;print(json.load(sys.stdin)["tags"]["latest"])')
fi
curl -sf "https://cdn.jsdelivr.net/npm/@foxreis/tizentube@$VERSION/dist/userScript.js" -o "$ROOT/proxy/userScript.js"
echo "userScript.js -> $VERSION ($(wc -c < "$ROOT/proxy/userScript.js") bytes)"
echo "Проверь, что в логе после деплоя есть 'userscript patched: 1' (иначе патч body-observer устарел)."
