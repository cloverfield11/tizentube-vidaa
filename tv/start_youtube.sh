#!/bin/sh

echo "launch youtube"

if [ ! -d  "/APPS/.cobalt_storage/icu" ]; then
  mkdir -p  /APPS/.cobalt_storage/icu
fi

if [ ! -d  "/var/local/youtube/.cache/cobalt" ]; then
  mkdir -p  /var/local/youtube/.cache/cobalt
fi
export COBALT_CACHE_PATH="/var/local/youtube/.cache/cobalt"

export LD_LIBRARY_PATH="/usr/local/lib:/lib:/mtd_apexe/board/lib:/mtd_apexe/board/lib/libs:/mtd_apexe/board/lib/gstreamer:/mtd_apexe/board/lib/gstreamer/gstreamer-1.0:/mtd_apexe/board/lib/nlib:/mtd_apexe/board/lib/dfb:/opt/mmlib:/opt/youtube/content/app/cobalt/lib"
export FRAMEBUFFER="/dev/fb0"
export DFBHOME=/mtd_apexe/board/etc/mp
export COBALT_UVA_MSE_LIB=/usr/local/lib/libhisense-uva-backend.so
export COBALT_UVA_DRM_LIB=/usr/local/lib/libhisense-drm-backend.so

unset LD_PRELOAD

# Local YouTube proxy (ad blocking). Must be up before the app loads its URL.
if ! pidof ytproxy >/dev/null 2>&1 && [ -x /APPS/ytproxy ]; then
  /usr/local/bin/busybox setsid /APPS/ytproxy >/tmp/ytproxy.log 2>&1 </dev/null &
  sleep 1
fi

# Clear compiled JS cache
rm -rf /var/local/youtube/.cache/cobalt/compiled_js/*

echo apm param= "$*"

exec /opt/youtube/bin/youtube "$*"  --apptype=Youtube --retain_remote_typeface_cache_during_suspend

echo "finish launch youtube"
exit 0
