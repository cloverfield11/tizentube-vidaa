# Заметки: что выяснили

## Устройство
- Toshiba 43V35RP, платформа VIDAA, чип NT72690, 758 МБ ОЗУ (очень мало), aarch64.
- YouTube = Cobalt 25.lts (Evergreen), запускается скриптом `start_youtube.sh`.
- Доступ по SSH (dropbear, порт 2222, ключ) уже настроен через `PFMCheck` (см. ниже).
- DIAL: `http://<tv>:3367/apps/YouTube`, нужен заголовок `Origin: https://www.youtube.com`
  (иначе 403). Так можно запускать YouTube без пульта.

## Автозапуск и файлы на телеке
- `/var/local/pfmParse/PFMCheck` выполняется штатным `pfm-manager.sh` при загрузке, и через 5 секунд
  **перезаписывается из `/var/local/.a6q_PFMCheck_backup`**. Править надо оба файла.
  Там же стартует SSH — не ломать!
- `start_youtube.sh`, `start_youtube_tv.sh`, `status.ini` bind-смонтированы из `/var/local/youtube/`.
  Писать внутрь файла (`cat >`), иначе inode подменится.
- Память `/var/local` ~190 МБ, `/APPS` ~520 МБ — бинарь прокси лежит в `/APPS/ytproxy`.

## Грабли (в порядке нахождения)
1. **Диалог «Ошибка сети» при нормальном интернете** — приложение запускалось с неверным стартовым
   URL/прокси; сам интернет, DNS, TLS работали.
2. **Зависший процесс YouTube**: телек «будит» старый процесс, поэтому правки не применялись, пока
   его не убить. `ps` на телеке показывает только имя процесса, не путь: проверять `pidof youtube`.
3. **Cobalt требует заголовок `Content-Security-Policy`** у главной страницы. Если вырезать CSP,
   документ отвергается как «сетевая ошибка». CSP оставляем и ставим `nonce` из заголовка
   (не из тела HTML: там два разных nonce).
4. **userScript падал на первой строке**: `observe(document.body)` при `body == null` (скрипт
   вставляется в `<head>`). Из-за этого не выполнялось ничего дальше, включая перехват
   `JSON.parse` (вырезание рекламы). Лечится патчем в `init()` прокси:
   `.observe(document.body,…)` → `.observe(document.documentElement,…)`.
5. **Квадратики вместо иконок**: шрифты на `gstatic.com` без CORS, а страница на `localhost`.
   В CSS переписываем `url(//www.gstatic.com/ytlr/fonts/…)` → `/cors-bypass/https://…`.
6. **Красная плашка** `NO DEBUG ACCESS DOMAIN=localhost …`: отладочный `<yt-debug-watermark>`
   YouTube, включается, если хост не `www.youtube.com`/`accounts.google.com`.
   - `history.replaceState` в Cobalt **нет** (`is not a function`), параметр `env_hideWatermark`
     так не добавить.
   - Рабочее решение: раз в 0,4 с находить `yt-debug-watermark` и ставить `style.display='none'`.
   - Широкие CSS-хаки по классу (`.ZI6lfc`) не использовать: ломают вёрстку.

## Отладка без консоли
У Cobalt нет DevTools (`--remote-debugging-port` не работает), окно YouTube снять нельзя (рисует
мимо `/dev/fb0`/`fb1`; `scripts/fb_screenshot.sh` снимает только системный UI/диалоги).
Поэтому страница шлёт диагностику на `/_log?m=…` (ошибки JS, отчёты о DOM), прокси пишет её в
`/tmp/ytproxy.log`. Отчёты фиксированные и только читающие; удалённое выполнение произвольного
кода в страницу сознательно **не** добавляли.

## Откат
Бэкапы оригиналов (из старой установки) лежат на телеке в `/var/local/ytbackup_claude/`
(`PFMCheck.orig`, `a6q_PFMCheck_backup.orig`, `start_youtube.sh.orig`, `status.ini.orig`,
старый `yt_adblock_proxy`). Новые бэкапы `install-tv.sh` кладёт в `/var/local/ytbackup_tt/`.

## Идеи / TODO
- Вынести диагностику (`diagJS`/`reportJS`) за флаг, чтобы не слать лишнее в обычном режиме.
- Конфиг (адрес, порт, список хостов `cors-bypass`) вынести из кода.
- Проверка версии userScript при старте и предупреждение, если патч не применился.
- Закрыть порт SSH 2222 / вернуть файрвол, когда отладка не нужна.
