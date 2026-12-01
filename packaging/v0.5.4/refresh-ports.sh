# Runs in a transient unit outside the EmulationStation control group.
set -eu
port_pid=$1
port_start=$2
frontend_pid=$3
frontend_invocation=$4
proc=$5
remaining=$6
unit=emulationstation.service

while [ "$(awk '{ sub(/^.*\) /, ""); if (NF >= 20) print $20 }' "$proc/$port_pid/stat" 2>/dev/null || :)" = "$port_start" ]; do
    if [ "$remaining" -le 0 ]; then
        echo "Stark: timeout esperando o port e o perfnorm; lista não atualizada." >&2
        exit 1
    fi
    sleep 1
    remaining=$((remaining - 1))
done

# Avoid interrupting a new frontend session if it changed during the wait.
[ "$(systemctl show "$unit" -p MainPID --value)" = "$frontend_pid" ]
[ "$(systemctl show "$unit" -p InvocationID --value)" = "$frontend_invocation" ]
systemctl is-active --quiet "$unit"
sudo -n /usr/bin/systemctl restart "$unit"
