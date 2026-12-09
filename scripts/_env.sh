# общие настройки; переопределяются переменными окружения
TV_HOST="${TV_HOST:-192.168.1.20}"
TV_SSH_PORT="${TV_SSH_PORT:-2222}"
TV_DIAL_PORT="${TV_DIAL_PORT:-3367}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tv() { ssh -p "$TV_SSH_PORT" "root@$TV_HOST" "$@"; }
