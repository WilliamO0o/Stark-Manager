#!/bin/sh
# Exercise the supervisor without contacting systemd or a K36.
set -eu
base=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
fixture=$(mktemp -d)
trap 'rm -r -- "$fixture"' EXIT
mkdir -p "$fixture/bin" "$fixture/proc/12"
export FIXTURE="$fixture"
export PATH="$fixture/bin:$PATH"
cat >"$fixture/bin/systemctl" <<'MOCK'
#!/bin/sh
case "$*" in
    *MainPID*) echo 35 ;;
    *InvocationID*) cat "$FIXTURE/session" ;;
    is-active*) exit 0 ;;
    *) exit 1 ;;
esac
MOCK
cat >"$fixture/bin/sudo" <<'MOCK'
#!/bin/sh
[ "$*" = '-n /usr/bin/systemctl restart emulationstation.service' ]
[ ! -f "$FIXTURE/proc/12/stat" ]
printf 'restart\n' >>"$FIXTURE/calls"
MOCK
cat >"$fixture/bin/sleep" <<'MOCK'
#!/bin/sh
printf 'wait\n' >>"$FIXTURE/calls"
rm "$FIXTURE/proc/12/stat"
MOCK
chmod +x "$fixture/bin/"*
printf 'generation\n' >"$fixture/session"
awk 'BEGIN { printf "12 (port shell)"; for(i=1;i<20;i++) printf " x"; print " 101" }' >"$fixture/proc/12/stat"
sh "$base/refresh-ports.sh" 12 101 35 generation "$fixture/proc" 2
test "$(cat "$fixture/calls")" = "$(printf 'wait\nrestart')"
printf 'changed\n' >"$fixture/session"
if sh "$base/refresh-ports.sh" 12 101 35 generation "$fixture/proc" 2; then exit 1; fi
test "$(wc -l <"$fixture/calls")" -eq 2
printf 'generation\n' >"$fixture/session"
awk 'BEGIN { printf "12 (perfnorm)"; for(i=1;i<20;i++) printf " x"; print " 101" }' >"$fixture/proc/12/stat"
if sh "$base/refresh-ports.sh" 12 101 35 generation "$fixture/proc" 0; then exit 1; fi
test "$(wc -l <"$fixture/calls")" -eq 2
