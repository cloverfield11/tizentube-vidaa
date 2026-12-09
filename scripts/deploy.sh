#!/bin/bash
# Собрать, залить на телек, убить зависший YouTube и запустить заново (через DIAL).
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/_env.sh"
"$(dirname "${BASH_SOURCE[0]}")/build.sh"
tv 'pkill ytproxy; sleep 1; cat > /APPS/ytproxy.new && chmod 755 /APPS/ytproxy.new && mv /APPS/ytproxy.new /APPS/ytproxy' < "$ROOT/dist/ytproxy-arm64"
"$(dirname "${BASH_SOURCE[0]}")/restart-youtube.sh"
