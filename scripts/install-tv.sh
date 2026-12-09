#!/bin/bash
# Одноразовая установка файлов на телек: start_youtube.sh и status.ini.
# Пишем ВНУТРЬ существующих файлов (cat >), т.к. они bind-смонтированы:
# sed -i / mv подменили бы inode и телек продолжил бы видеть старый файл.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/_env.sh"
tv 'mkdir -p /var/local/ytbackup_tt && cp -n /var/local/youtube/start_youtube.sh /var/local/ytbackup_tt/start_youtube.sh.orig; cp -n /opt/youtube/status.ini /var/local/ytbackup_tt/status.ini.orig; ls /var/local/ytbackup_tt'
tv 'cat > /var/local/youtube/start_youtube.sh' < "$ROOT/tv/start_youtube.sh"
tv 'cat > /opt/youtube/status.ini' < "$ROOT/tv/status.ini"
echo "ok. Автозапуск при загрузке: см. tv/pfm-autostart.snippet (опционально)."
