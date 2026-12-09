#!/bin/bash
# Скриншот СИСТЕМНОГО интерфейса телека (лаунчер, диалоги) через /dev/fb0+fb1.
# Окно самого YouTube (Cobalt) так снять нельзя — он рисует мимо этих буферов.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/_env.sh"
OUT="${1:-$ROOT/shot}"
tv 'dd if=/dev/fb0 bs=5120 count=2160 2>/dev/null' > "$OUT.fb0"
tv 'dd if=/dev/fb1 bs=5120 count=2160 2>/dev/null' > "$OUT.fb1"
python3 -I "$(dirname "${BASH_SOURCE[0]}")/fb_to_png.py" "$OUT"
rm -f "$OUT.fb0" "$OUT.fb1"
