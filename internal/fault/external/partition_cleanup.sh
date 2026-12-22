# Called after chaosd removed the active jump. Only remove one detached
# OUTPUT chain whose sole rule matches this execution's device and set.
set -euo pipefail
uid=$1
device=$2
[[ "$uid" =~ ^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$ ]]
[[ "$device" =~ ^[A-Za-z0-9_.:-]+$ ]]
name=chaos-${uid:0:16}
rules=$(sudo -n iptables -t filter -S)
sets=$(sudo -n ipset list -name)
if ! grep -Fxq -- "$name" <<<"$sets"; then
  if grep -F -- "--match-set $name " <<<"$rules"; then exit 1; fi
  exit 0
fi
match=$(grep -F -- "--match-set $name " <<<"$rules")
chain=$(awk '{print $2}' <<<"$match")
[[ "$chain" =~ ^OUTPUT/${uid:0:5}_[a-f0-9]+_$ ]]
[[ "$match" == "-A $chain -o $device -m set --match-set $name dst,dst -j DROP" ]]
[[ $(grep -F -- "$chain" <<<"$rules") == "$(printf '%s\n%s' "-N $chain" "$match")" ]]
[[ $(sudo -n ipset list "$name" | awk '/^References:/{print $2}') == 1 ]]
sudo -n iptables -t filter -D "$chain" -o "$device" -m set --match-set "$name" dst,dst -j DROP
sudo -n iptables -t filter -X "$chain"
sudo -n ipset destroy "$name"
rules=$(sudo -n iptables -t filter -S)
sets=$(sudo -n ipset list -name)
if grep -F -- "$chain" <<<"$rules" || grep -Fx -- "$name" <<<"$sets"; then exit 1; fi
