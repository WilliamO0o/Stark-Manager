#!/bin/sh
# Experimental launcher for the verified dArkOS4Clone K36 unit.
set -eu
umask 077

es=emulationstation.service
supervisor=stark-k36-experimental.service
systemctl=/usr/bin/systemctl
base=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd -P)

fail() { printf '%s\n' "$*" >&2; exit 1; }

case "$base" in
    /tmp/stark-k36-experimental.*) ;;
    *) fail "Execute a partir de uma pasta /tmp/stark-k36-experimental.*." ;;
esac
[ "$(id -un)" = ark ] || fail "Execute como ark, sem sudo no lançador."
[ "$(uname -m)" = aarch64 ] || fail "Este lançador é para o K36 ARM64."
[ "$(findmnt -n -o FSTYPE -T "$base")" = tmpfs ] || fail "A pasta de trabalho precisa estar em RAM."
case ",$(findmnt -n -o OPTIONS -T "$base")," in
    *,noexec,*) fail "A pasta temporária não permite execução." ;;
esac
[ -x "$base/stark" ] && [ ! -L "$base/stark" ] || fail "Binário Stark ausente na pasta temporária."
[ ! -e /home/ark/.config/.BOOT_TO_RETROARCH ] || fail "A configuração atual inicia RetroArch."
[ "$("$systemctl" show -p FragmentPath --value "$es")" = /etc/systemd/system/emulationstation.service ] ||
    fail "Arquivo da unidade EmulationStation inesperado."
[ "$("$systemctl" show -p User --value "$es")" = ark ] || fail "Usuário da unidade inesperado."
case "$("$systemctl" show -p ExecStart --value "$es")" in
    *"path=/usr/bin/emulationstation/emulationstation.sh ;"*) ;;
    *) fail "O comando de início do EmulationStation não corresponde ao K36 verificado." ;;
esac
[ "$("$systemctl" show -p ActiveState --value "$es")" = active ] ||
    fail "O EmulationStation precisa estar ativo antes do teste."
pid=$("$systemctl" show -p MainPID --value "$es")
case "$pid" in
    ''|0|*[!0-9]*) fail "PID inesperado para o EmulationStation." ;;
esac
grep -Fxq '0::/system.slice/emulationstation.service' "/proc/$pid/cgroup" ||
    fail "A sessão ativa não pertence à unidade esperada."
if grep -Eq '^0::/system.slice/emulationstation[.]service(/|$)' /proc/self/cgroup; then
    fail "Use uma sessão SSH independente do EmulationStation."
fi

case "${1:-}" in
    --check) printf '%s\n' "Sessão $es verificada (PID $pid). O vídeo continua com o EmulationStation."; exit 0 ;;
    '') ;;
    *) fail "Uso: $0 [--check]" ;;
esac

for folder in "$base/session-cache" "$base/session-config"; do
    [ ! -L "$folder" ] || fail "Recusado diretório temporário simbólico: $folder"
    mkdir -p -- "$folder"
    [ "$(findmnt -n -o FSTYPE -T "$folder")" = tmpfs ] ||
        fail "Cache e configuração precisam permanecer em RAM."
done

# PID 1 supervises the test. The two privileged commands target only the
# verified unit. The Stark process and its configuration run as ark.
exec sudo -n /usr/bin/systemd-run --unit="$supervisor" --wait --collect     --service-type=exec --uid=ark --working-directory="$base"     --property='ExecStartPre=+/usr/bin/systemctl stop emulationstation.service'     --property="ExecStopPost=+/bin/sh -c 'sleep 1; exec /usr/bin/systemctl start emulationstation.service'"     --setenv=SDL_VIDEODRIVER=KMSDRM     --setenv=SDL_VIDEO_EGL_DRIVER=libEGL.so     --setenv=XDG_RUNTIME_DIR="/run/user/$(id -u)"     --setenv=XDG_CACHE_HOME="$base/session-cache"     --setenv=XDG_CONFIG_HOME="$base/session-config"     -- "$base/stark" gui
