#!/bin/sh
# Port launcher for the K36. The EmulationStation owns the surrounding
# perfmax / perfnorm sequence and remains running throughout.
set -eu
umask 077

binary=/opt/stark-manager/stark
runtime="/tmp/stark-manager-ports-$(id -u)"

[ -x "$binary" ] || { echo "Binário do Stark indisponível: $binary" >&2; exit 1; }
if [ ! -d "$runtime" ]; then
    mkdir -- "$runtime"
fi
[ ! -L "$runtime" ] && [ -O "$runtime" ] && [ "$(stat -c '%a' "$runtime")" = 700 ] &&
    [ "$(findmnt -n -o FSTYPE -T "$runtime")" = tmpfs ] || {
    echo "Diretório temporário privado indisponível: $runtime" >&2
    exit 1
}

for folder in "$runtime/cache" "$runtime/config"; do
    [ ! -L "$folder" ] || { echo "Diretório temporário simbólico: $folder" >&2; exit 1; }
    mkdir -p -- "$folder"
    [ "$(findmnt -n -o FSTYPE -T "$folder")" = tmpfs ] || exit 1
done

export XDG_CACHE_HOME="$runtime/cache"
export XDG_CONFIG_HOME="$runtime/config"
export SDL_VIDEODRIVER=KMSDRM
export SDL_VIDEO_EGL_DRIVER=libEGL.so
cd /opt/stark-manager

status=0
{
    printf '\n%s: iniciando Stark pelo menu Ports\n' "$(date -Iseconds)"
    "$binary" gui --k36 || status=$?
    printf '%s: Stark retornou (código %s)\n' "$(date -Iseconds)" "$status"
} >>"$runtime/launch.log" 2>&1
exit "$status"
