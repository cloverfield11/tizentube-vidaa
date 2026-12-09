# TizenTube VIDAA

🇬🇧 [English version](README.md) · 🇷🇺 Русская версия (эта страница)

Наш форк подхода TizenTube для **Toshiba 43V35RP (VIDAA, Cobalt 25 / Evergreen)**:
YouTube без рекламы через маленький локальный прокси на самом телеке.

Скрипт блокировки рекламы — открытый [TizenTube](https://github.com/reisxd/TizenTube)
(npm `@foxreis/tizentube`). Всё остальное (прокси, интеграция с VIDAA, патчи) — наше.

## Как это работает

```
Cobalt (YouTube) ──http──▶ 127.0.0.1:8099  ytproxy ──https──▶ youtube.com / googlevideo / gstatic
                              │
                              ├─ HTML  /tv  → вставляем userScript.js (TizenTube) + служебные скрипты
                              ├─ CSS        → шрифты иконок и url(//…) переписываем на свой origin/https
                              └─ /cors-bypass/<https-url> → проксирование с CORS (так хочет userScript)
```

- Без подмены HTTPS (MITM): ни своих сертификатов, ни `--proxy`. Корневые CA вшиты в бинарник.
- Cobalt открывает `http://localhost:8099/tv` (задаётся в `/opt/youtube/status.ini`).
- Прокси стартует из `start_youtube.sh` (и опционально при загрузке через `PFMCheck`).

## Структура

| Путь | Что |
|---|---|
| `proxy/` | исходники прокси на Go (`main.go`) + вшитый `userScript.js` |
| `tv/start_youtube.sh` | скрипт запуска YouTube на телеке (стартует прокси) |
| `tv/status.ini` | стартовый URL YouTube → `http://localhost:8099/tv` |
| `tv/pfm-autostart.snippet` | строка автозапуска при загрузке (опционально) |
| `scripts/` | сборка, деплой, перезапуск, обновление скрипта, скриншоты системного UI |
| `docs/NOTES.md` | что выяснили: грабли, причины, как отлаживали |

## Быстрый старт

Нужны: Go, доступ по SSH к телеку (по умолчанию `root@192.168.1.20:2222`; переопределяется `TV_HOST`, `TV_SSH_PORT`).

```bash
./scripts/install-tv.sh      # один раз: start_youtube.sh и status.ini на телек (с бэкапом)
./scripts/deploy.sh          # собрать, залить прокси, перезапустить YouTube
./scripts/update-userscript.sh   # обновить скрипт TizenTube, потом снова deploy.sh
```

## Важно помнить

- Телек держит **старый процесс YouTube в фоне** и «будит» его вместо нового запуска.
  После любых правок его надо убивать (`scripts/restart-youtube.sh` это делает).
- `start_youtube.sh` и `status.ini` на телеке **bind-смонтированы**: писать только внутрь файла
  (`cat > файл`), а не `sed -i`/`mv` — иначе телек продолжит видеть старый inode.
- Скрипт запуска выполняется от пользователя `321`, лог прокси пишем в `/tmp`, не в `/var/log`.
- В логе после старта должно быть `userscript patched: 1`, иначе патч body-observer устарел
  (см. `docs/NOTES.md`).
