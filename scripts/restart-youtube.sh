#!/bin/bash
# ВАЖНО: телек держит старый процесс YouTube в фоне и «будит» его вместо нового запуска,
# поэтому после любых правок процесс надо убивать. Потом запуск через DIAL.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/_env.sh"
tv 'kill $(pidof youtube) 2>/dev/null; sleep 2; echo "youtube: $(pidof youtube || echo stopped)"'
curl -s -m 20 -o /dev/null -w "DIAL launch: %{http_code}\n" -X POST \
  -H "Origin: https://www.youtube.com" -H "Content-Type: text/plain" --data "" \
  "http://$TV_HOST:$TV_DIAL_PORT/apps/YouTube"
