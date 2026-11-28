#!/bin/sh
# Instala os dois arquivos do pacote experimental do K36.
set -eu

fail() { printf '%s\n' "$*" >&2; exit 1; }
as_user() { "$@"; }
as_root() {
    if [ -n "${DESTDIR:-}" ]; then "$@"; else sudo -n "$@"; fi
}

case "${1:-}" in
    '') operation=install ;;
    --uninstall) operation=uninstall ;;
    *) fail "Uso: $0 [--uninstall]" ;;
esac
[ "$#" -le 1 ] || fail "Uso: $0 [--uninstall]"

package=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd -P)
cd "$package"
sha256sum -c --strict SHA256SUMS

stage=
if [ -n "${DESTDIR:-}" ]; then
    case "$DESTDIR" in /*) ;; *) fail "DESTDIR precisa ser absoluto." ;; esac
    stage=$(CDPATH='' cd -- "$DESTDIR" && pwd -P)
    [ "$stage" != / ] || fail "Use um diretório de teste diferente de /."
else
    [ "$(uname -m)" = aarch64 ] || fail "Use este pacote no K36 ARM64."
    [ "$(id -un)" = ark ] || fail "Execute como ark, sem sudo no instalador."
    mountpoint -q /roms || fail "/roms precisa estar montado."
fi

app="$stage/opt/stark-manager"
ports="$stage/roms/ports"
binary="$app/stark"
shortcut="$ports/Stark Manager.sh"

[ -d "$ports" ] && [ ! -L "$ports" ] || fail "Diretório Ports indisponível: $ports"
[ "$(CDPATH='' cd -- "$ports" && pwd -P)" = "$ports" ] || fail "O caminho de Ports contém link simbólico."
[ -d "$stage/opt" ] && [ ! -L "$stage/opt" ] || fail "Diretório opt indisponível."
[ ! -L "$app" ] || fail "O diretório do Stark é um link simbólico."

check_destination() {
    [ ! -L "$2" ] || fail "Link simbólico recusado: $2"
    if [ -e "$2" ]; then
        [ -f "$2" ] && cmp -s -- "$1" "$2" || fail "Arquivo diferente preservado: $2"
    fi
}

place() (
    runner=$1
    source=$2
    target=$3
    if [ -e "$target" ]; then
        [ -x "$target" ] || fail "Arquivo sem permissão de execução: $target"
        exit 0
    fi
    temporary=$("$runner" mktemp "$(dirname -- "$target")/.stark-install.XXXXXX")
    trap '"$runner" rm -f -- "$temporary"' EXIT
    trap 'exit 1' HUP INT TERM
    "$runner" install -m 0755 -- "$source" "$temporary"
    "$runner" mv -nT -- "$temporary" "$target"
    check_destination "$source" "$target"
    [ -x "$target" ] || fail "Arquivo sem permissão de execução: $target"
)

check_destination "$package/stark" "$binary"
check_destination "$package/Stark Manager.sh" "$shortcut"

if [ "$operation" = uninstall ]; then
    if [ -f "$shortcut" ]; then rm -- "$shortcut"; fi
    if [ -f "$binary" ]; then as_root rm -- "$binary"; fi
    if [ -d "$app" ]; then as_root rmdir -- "$app" 2>/dev/null || :; fi
    printf '%s\n' "Arquivos deste pacote removidos."
    exit 0
fi

if [ ! -d "$app" ]; then as_root install -d -m 0755 -- "$app"; fi
place as_root "$package/stark" "$binary"
place as_user "$package/Stark Manager.sh" "$shortcut"
printf '%s\n' "Instalado em $binary. Abra Ports → Stark Manager."
